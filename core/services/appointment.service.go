package services

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/diagnoxix/adapters/db"
	"github.com/diagnoxix/adapters/external/paystack"
	"github.com/diagnoxix/adapters/external/templates/emails"
	"github.com/diagnoxix/core/domain"
	"github.com/diagnoxix/core/ports"
	"github.com/diagnoxix/core/utils"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/labstack/echo/v4"
)

// CreateAppointment creates a new appointment and associated schedule
func (service *ServicesHandler) CreateAppointment(context echo.Context) error {
	// Authenticate and authorize user - owner or manager only
	currentUser, err := PrivateMiddlewareContext(context, []db.UserEnum{db.UserEnumPATIENT})
	if err != nil {
		utils.Error("Failed to validate user",
			utils.LogField{Key: "error", Value: err.Error()})
		return utils.ErrorResponse(http.StatusUnauthorized, err, context)
	}

	// Parse appointment creation request
	dto, _ := context.Get(utils.ValidatedBodyDTO).(*domain.CreateAppointmentDTO)

	ctx := context.Request().Context()
	// Start transaction
	tx, err := service.appointmentPort.BeginTx(ctx)
	if err != nil {
		utils.Error("Failed to start transaction",
			utils.LogField{Key: "error", Value: err.Error()})
		return utils.ErrorResponse(http.StatusInternalServerError, err, context)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Normalize test type format
	testType := strings.ToUpper(strings.ReplaceAll(string(dto.TestType), " ", "_"))
	if !service.appointmentPort.IsValidTestType(ctx, testType) {
		utils.Error("Failed to validate test_type",
			utils.LogField{Key: "error", Value: "Invalid test type"})
		return utils.ErrorResponse(
			http.StatusBadRequest,
			fmt.Errorf("invalid test type: %s", testType),
			context,
		)
	}
	// Use the validated test type for schedule creation
	scheduleParams := db.Create_Diagnostic_ScheduleParams{
		UserID:             currentUser.UserID.String(),
		DiagnosticCentreID: dto.DiagnosticCentreID.String(),
		ScheduleTime:       toTimestamptz(dto.AppointmentDate),
		Doctor:             string(dto.PreferredDoctor),
		TestType:           testType,
		Notes:              toText(dto.Notes),
		AcceptanceStatus:   db.ScheduleAcceptanceStatusACCEPTED, // Auto-accept the schedule since validation is done
	}

	schedule, err := tx.CreateSchedule(ctx, scheduleParams)
	if err != nil {
		utils.Error("Failed to create schedule",
			utils.LogField{Key: "error", Value: err.Error()},
			utils.LogField{Key: "user_id", Value: currentUser.UserID})
		return utils.ErrorResponse(
			http.StatusUnprocessableEntity,
			err,
			context,
		)
	}

	// Create appointment with confirmed status since schedule is auto-accepted
	appointmentParams := db.CreateAppointmentParams{
		PatientID:          currentUser.UserID.String(),
		ScheduleID:         schedule.ID,
		DiagnosticCentreID: dto.DiagnosticCentreID.String(),
		AppointmentDate:    toTimestamptz(dto.AppointmentDate),
		TimeSlot: fmt.Sprintf("%s-%s",
			dto.AppointmentDate.Format("15:04"),
			dto.AppointmentDate.Add(30*time.Minute).Format("15:04")),
		Status: db.AppointmentStatusPending,
		Notes:  toText(dto.Notes),
	}

	appointment, err := tx.CreateAppointment(ctx, appointmentParams)
	if err != nil {
		utils.Error("Failed to create appointment",
			utils.LogField{Key: "error", Value: err.Error()},
			utils.LogField{Key: "patient_id", Value: currentUser.UserID.String()})
		return utils.ErrorResponse(http.StatusUnprocessableEntity, err, context)
	}

	paystackResponse, err := service.createAppointmentPayment(
		context,
		ctx,
		tx,
		currentUser.UserID.String(),
		dto,
		appointment,
		schedule.ScheduleTime,
		testType,
	)
	if err != nil {
		return err
	}

	// Commit transaction
	if err := tx.Commit(ctx); err != nil {
		utils.Error("Failed to commit appointment transaction",
			utils.LogField{Key: "error", Value: err.Error()})
		return utils.ErrorResponse(
			http.StatusInternalServerError,
			errors.New("failed to commit appointment transaction"),
			context,
		)
	}

	return utils.ResponseMessage(http.StatusCreated, map[string]interface{}{
		"message":     "Appointment created successfully",
		"appointment": appointment,
		"reference":   paystackResponse.Data,
	}, context)
}

func (service *ServicesHandler) createAppointmentPayment(
	context echo.Context,
	ctx context.Context,
	tx ports.AppointmentTx,
	patientID string,
	dto *domain.CreateAppointmentDTO,
	appointment *db.Appointment,
	scheduleTime pgtype.Timestamptz,
	testType string,
) (*paystack.PaystackTransactionResponse, error) {
	var amount pgtype.Numeric
	formattedAmount := fmt.Sprintf("%.2f", dto.Amount)
	if err := amount.Scan(formattedAmount); err != nil {
		utils.Error("Failed to convert amount to numeric",
			utils.LogField{Key: "error", Value: err.Error()},
			utils.LogField{Key: "amount", Value: formattedAmount})
		return nil, utils.ErrorResponse(http.StatusBadRequest, errors.New("invalid amount format"), context)
	}

	paymentReference := fmt.Sprintf("MED-%s-%s", appointment.ID, time.Now().Format("20060102150405"))
	metadata := map[string]interface{}{
		"appointment_id":       appointment.ID,
		"patient_id":           patientID,
		"diagnostic_centre_id": dto.DiagnosticCentreID.String(),
		"test_type":            testType,
		"scheduled_time":       scheduleTime,
	}

	paystackResponse, err := service.initializeAppointmentPayment(
		ctx, patientID, appointment.ID, paymentReference, dto.Amount, metadata,
	)
	if err != nil {
		return nil, utils.ErrorResponse(http.StatusInternalServerError, err, context)
	}
	utils.Info("Payment initialized successfully",
		utils.LogField{Key: "paystack_response", Value: paystackResponse},
		utils.LogField{Key: "appointment_id", Value: appointment.ID})

	metadataBytes, err := utils.MarshalJSONField(paystackResponse)
	if err != nil {
		utils.Error("Failed to marshal payment metadata",
			utils.LogField{Key: "error", Value: err.Error()})
		return nil, utils.ErrorResponse(http.StatusInternalServerError, err, context)
	}

	payment, err := tx.CreatePayment(ctx, db.Create_PaymentParams{
		AppointmentID:      appointment.ID,
		PatientID:          patientID,
		DiagnosticCentreID: dto.DiagnosticCentreID.String(),
		Amount:             amount,
		Currency:           "NGN",
		PaymentMethod:      db.PaymentMethodCard,
		PaymentProvider:    db.PaymentProviderPAYSTACK,
		PaymentMetadata:    metadataBytes,
		ProviderMetadata:   metadataBytes,
		ProviderReference:  pgtype.Text{String: paymentReference, Valid: true},
		TransactionID:      pgtype.Text{String: paystackResponse.Data.Reference, Valid: true},
	})
	if err != nil {
		utils.Error("Failed to create payment",
			utils.LogField{Key: "error", Value: err.Error()},
			utils.LogField{Key: "appointment_id", Value: appointment.ID})
		return nil, utils.ErrorResponse(http.StatusInternalServerError, err, context)
	}

	paymentUUID, err := uuid.Parse(payment.ID)
	if err != nil {
		utils.Error("Failed to parse payment UUID",
			utils.LogField{Key: "error", Value: err.Error()})
		return nil, utils.ErrorResponse(http.StatusInternalServerError, err, context)
	}

	metadataJSON, err := utils.MarshalJSONField(metadata)
	if err != nil {
		utils.Error("Failed to marshal notification metadata",
			utils.LogField{Key: "error", Value: err.Error()})
		return nil, utils.ErrorResponse(http.StatusInternalServerError, err, context)
	}

	service.createAppointmentNotification(ctx, tx, patientID, appointment.ID, dto, metadataJSON)

	if _, err := tx.UpdateAppointment(ctx, db.UpdateAppointmentPaymentParams{
		ID:            appointment.ID,
		PaymentID:     pgtype.UUID{Bytes: paymentUUID, Valid: true},
		PaymentStatus: db.NullPaymentStatus{PaymentStatus: db.PaymentStatusPending, Valid: true},
		PaymentAmount: amount,
		Status:        db.AppointmentStatusPending,
	}); err != nil {
		utils.Error("Failed to update appointment",
			utils.LogField{Key: "error", Value: err.Error()},
			utils.LogField{Key: "appointment_id", Value: appointment.ID})
		return nil, utils.ErrorResponse(http.StatusInternalServerError, err, context)
	}

	return paystackResponse, nil
}

func (service *ServicesHandler) createAppointmentNotification(
	ctx context.Context,
	tx ports.AppointmentTx,
	patientID string,
	appointmentID string,
	dto *domain.CreateAppointmentDTO,
	metadata []byte,
) {
	if _, err := tx.CreateNotification(ctx, db.CreateNotificationParams{
		UserID:   patientID,
		Type:     db.NotificationTypeAPPOINTMENTCREATED,
		Title:    dto.TestType,
		Message:  dto.TestType,
		Metadata: metadata,
	}); err != nil {
		utils.Error("Failed to create appointment notification",
			utils.LogField{Key: "error", Value: err.Error()},
			utils.LogField{Key: "appointment_id", Value: appointmentID})
	}
}

func (service *ServicesHandler) initializeAppointmentPayment(
	ctx context.Context,
	patientID string,
	appointmentID string,
	reference string,
	amount float64,
	metadata map[string]interface{},
) (*paystack.PaystackTransactionResponse, error) {
	user, err := service.userPort.GetUser(ctx, patientID)
	if err != nil {
		utils.Error("Failed to get user email",
			utils.LogField{Key: "error", Value: err.Error()},
			utils.LogField{Key: "appointment_id", Value: appointmentID})
		return nil, err
	}

	response, err := service.paymentService.InitializeTransaction(user.Email.String, reference, amount, metadata)
	if err != nil {
		utils.Error("Failed to initialize payment",
			utils.LogField{Key: "error", Value: err.Error()},
			utils.LogField{Key: "appointment_id", Value: appointmentID})
		return nil, err
	}
	return response, nil
}

func (service *ServicesHandler) ConfirmAppointment(context echo.Context) error {
	// Authentication check
	currentUser, err := PrivateMiddlewareContext(context, []db.UserEnum{db.UserEnumPATIENT})
	if err != nil {
		return utils.ErrorResponse(http.StatusUnauthorized, err, context)
	}

	// Get validated DTO
	dto := context.Get(utils.ValidatedBodyDTO).(*domain.ConfirmAppointmentDTO)

	ctx := context.Request().Context()

	// Start transaction
	tx, err := service.appointmentPort.BeginTx(ctx)
	if err != nil {
		utils.Error("Failed to start transaction",
			utils.LogField{Key: "error", Value: err.Error()})
		return utils.ErrorResponse(http.StatusInternalServerError, err, context)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Verify and update payment first
	payment, err := service.verifyAndUpdatePayment(ctx, dto.ProviderReference)
	if err != nil {
		utils.Error("Payment verification failed",
			utils.LogField{Key: "error", Value: err.Error()},
			utils.LogField{Key: "reference", Value: dto.ProviderReference})
		return utils.ErrorResponse(http.StatusBadRequest, err, context)
	}

	appointment, err := service.getAppointmentWithRetries(ctx, dto.AppointmentID)
	if err != nil {
		return utils.ErrorResponse(http.StatusNotFound, errors.New("appointment not found"), context)
	}

	if err := validateAppointmentConfirmation(context, appointment, currentUser.UserID.String(), currentUser.UserID); err != nil {
		return err
	}

	// Parse payment ID string to UUID
	paymentUUID, err := uuid.Parse(payment.ID)
	if err != nil {
		utils.Error("Failed to parse payment UUID",
			utils.LogField{Key: "error", Value: err.Error()})
		return utils.ErrorResponse(http.StatusInternalServerError, err, context)
	}

	// Update appointment status
	confirmedAppointment, err := tx.UpdateAppointment(ctx, db.UpdateAppointmentPaymentParams{
		ID:            appointment.ID,
		PaymentID:     pgtype.UUID{Bytes: paymentUUID, Valid: true},
		PaymentStatus: db.NullPaymentStatus{PaymentStatus: db.PaymentStatusSuccess, Valid: true},
		PaymentAmount: payment.Amount,
		Status:        db.AppointmentStatusConfirmed,
	})
	if err != nil {
		utils.Error("Failed to update appointment status",
			utils.LogField{Key: "error", Value: err.Error()},
			utils.LogField{Key: "appointment_id", Value: appointment.ID})
		return utils.ErrorResponse(http.StatusInternalServerError, err, context)
	}

	metadata := map[string]interface{}{
		"appointment_id":       appointment.ID,
		"patient_id":           currentUser.UserID.String(),
		"diagnostic_centre_id": appointment.DiagnosticCentreID,
	}

	metadataJSON, err := utils.MarshalJSONField(metadata)
	if err != nil {
		utils.Error("Failed to marshal notification metadata",
			utils.LogField{Key: "error", Value: err.Error()})
		return utils.ErrorResponse(http.StatusInternalServerError, err, context)
	}

	_, err = tx.CreateNotification(ctx, db.CreateNotificationParams{
		UserID:   currentUser.UserID.String(),
		Type:     db.NotificationTypeAPPOINTMENTCONFIRMED,
		Title:    dto.PaymentMethod,
		Message:  dto.ProviderReference,
		Metadata: metadataJSON,
	})
	if err != nil {
		utils.Error("Failed to create confirm notification",
			utils.LogField{Key: "error", Value: err.Error()},
			utils.LogField{Key: "appointment_id", Value: appointment.ID},
		)
	}

	// Commit transaction
	if err := tx.Commit(ctx); err != nil {
		utils.Error("Failed to commit transaction",
			utils.LogField{Key: "error", Value: err.Error()})
		return utils.ErrorResponse(http.StatusInternalServerError, errors.New("failed to commit transaction"), context)
	}

	// Send confirmation email asynchronously
	go service.sendAppointmentConfirmationEmail(confirmedAppointment)

	utils.Info("Appointment confirmed successfully",
		utils.LogField{Key: "appointment_id", Value: appointment.ID},
		utils.LogField{Key: "status", Value: "confirmed"},
		utils.LogField{Key: "user_id", Value: currentUser.UserID})

	return utils.ResponseMessage(http.StatusOK, map[string]interface{}{
		"message":     "Appointment confirmed successfully",
		"appointment": confirmedAppointment,
	}, context)
}

func (service *ServicesHandler) getAppointmentWithRetries(ctx context.Context, appointmentID string) (*db.Appointment, error) {
	var appointment *db.Appointment
	var err error
	for retries := 0; retries < 3; retries++ {
		appointment, err = service.appointmentPort.GetAppointment(ctx, appointmentID)
		if err == nil {
			return appointment, nil
		}
		if retries < 2 {
			time.Sleep(time.Duration(retries+1) * 100 * time.Millisecond)
			continue
		}
	}

	utils.Error("Failed to get appointment after retries",
		utils.LogField{Key: "error", Value: err.Error()},
		utils.LogField{Key: "appointment_id", Value: appointmentID})
	return nil, err
}

func validateAppointmentConfirmation(
	context echo.Context,
	appointment *db.Appointment,
	patientID string,
	userID uuid.UUID,
) error {
	if appointment.PatientID != patientID {
		utils.Error("Unauthorized appointment confirmation attempt",
			utils.LogField{Key: "appointment_id", Value: appointment.ID},
			utils.LogField{Key: "user_id", Value: userID})
		return utils.ErrorResponse(http.StatusForbidden, errors.New("not authorized to confirm this appointment"), context)
	}

	if appointment.Status != db.AppointmentStatusPending {
		utils.Error("Invalid appointment status for confirmation",
			utils.LogField{Key: "appointment_id", Value: appointment.ID},
			utils.LogField{Key: "status", Value: appointment.Status})
		return utils.ErrorResponse(http.StatusBadRequest, errors.New("appointment cannot be confirmed in its current state"), context)
	}

	now := time.Now()
	appointmentTime := appointment.AppointmentDate.Time
	if appointmentTime.Before(now) {
		isToday := appointmentTime.Year() == now.Year() &&
			appointmentTime.Month() == now.Month() &&
			appointmentTime.Day() == now.Day()
		if !isToday || now.Sub(appointmentTime) > 15*time.Minute {
			utils.Error("Attempt to confirm past appointment",
				utils.LogField{Key: "appointment_id", Value: appointment.ID},
				utils.LogField{Key: "appointment_time", Value: appointmentTime},
				utils.LogField{Key: "current_time", Value: now})
			return utils.ErrorResponse(http.StatusBadRequest, errors.New("cannot confirm appointments in the past"), context)
		}
	}

	return nil
}

// GetAppointment retrieves an appointment by ID and PatientID
func (service *ServicesHandler) GetAPatientAppointment(context echo.Context) error {
	// Authentication check
	currentUser, err := PrivateMiddlewareContext(context, []db.UserEnum{db.UserEnumPATIENT})
	if err != nil {
		return utils.ErrorResponse(http.StatusUnauthorized, err, context)
	}

	// Get validated DTO
	dto := context.Get(utils.ValidatedQueryParamDTO).(*domain.GetAppointmentDTO)

	// Get appointment
	appointment, err := service.appointmentPort.GetAPatientAppointment(context.Request().Context(), db.GetAPatientAppointmentParams{ID: dto.AppointmentID, PatientID: currentUser.UserID.String()})
	if err != nil {
		return utils.ErrorResponse(http.StatusNotFound, errors.New("appointment not found"), context)
	}

	// Verify ownership
	if appointment.PatientID != currentUser.UserID.String() {
		return utils.ErrorResponse(http.StatusForbidden, errors.New("not authorized to view this appointment"), context)
	}

	return utils.ResponseMessage(http.StatusOK, appointment, context)
}

// ListAppointments lists appointments based on filters
func (service *ServicesHandler) ListAppointments(context echo.Context) error {
	// Authentication check
	currentUser, err := PrivateMiddlewareContext(context, []db.UserEnum{db.UserEnumPATIENT})
	if err != nil {
		return utils.ErrorResponse(http.StatusUnauthorized, err, context)
	}

	// Get validated DTO
	dto, ok := context.Get(utils.ValidatedQueryParamDTO).(*domain.ListAppointmentsDTO)
	if !ok || dto == nil {
		return utils.ErrorResponse(http.StatusBadRequest, errors.New("invalid query"), context)
	}

	// If no date range specified, default to next 30 days
	if dto.FromDate.IsZero() {
		dto.FromDate = time.Now()
	}
	if dto.ToDate.IsZero() {
		dto.ToDate = dto.FromDate.AddDate(0, 1, 0) // 1 month from FromDate
	}

	// Build status array
	var statuses []string
	if dto.Status != "" {
		switch dto.Status {
		case "pending":
			statuses = []string{string(db.AppointmentStatusPending)}
		case "confirmed":
			statuses = []string{string(db.AppointmentStatusConfirmed)}
		case "in_progress":
			statuses = []string{string(db.AppointmentStatusInProgress)}
		case "completed":
			statuses = []string{string(db.AppointmentStatusCompleted)}
		case "cancelled":
			statuses = []string{string(db.AppointmentStatusCancelled)}
		case "rescheduled":
			statuses = []string{string(db.AppointmentStatusRescheduled)}
		default:
			return fmt.Errorf("invalid status: %s", dto.Status)
		}
	}

	param, _ := SetDefaultPagination(&dto.PaginationQueryDTO).(*domain.PaginationQueryDTO)
	// Get appointments

	params := db.GetPatientAppointmentsParams{
		PatientID:         currentUser.UserID.String(),
		Column2:           statuses, // Status array
		AppointmentDate:   toTimestamptz(dto.FromDate),
		AppointmentDate_2: toTimestamptz(dto.ToDate),
		Limit:             param.GetLimit(),
		Offset:            param.GetOffset(),
	}

	appointments, err := service.appointmentPort.ListAppointments(context.Request().Context(), params)
	if err != nil {
		utils.Error("Failed to list appointments",
			utils.LogField{Key: "error", Value: err.Error()},
			utils.LogField{Key: "user_id", Value: currentUser.UserID.String()})
		return utils.ErrorResponse(http.StatusInternalServerError, err, context)
	}

	// If len equals zero
	if len(appointments) == 0 {
		return utils.ResponseMessage(http.StatusOK, []interface{}{}, context)
	}

	return utils.ResponseMessage(http.StatusOK, appointments, context)
}

// CancelAppointment cancels an existing appointment
func (service *ServicesHandler) CancelAppointment(context echo.Context) error {
	// Authentication check
	currentUser, err := PrivateMiddlewareContext(context, []db.UserEnum{db.UserEnumPATIENT})
	if err != nil {
		return utils.ErrorResponse(http.StatusUnauthorized, err, context)
	}

	// Get validated DTO
	dto := context.Get(utils.ValidatedBodyDTO).(*domain.CancelAppointmentDTO)

	ctx := context.Request().Context()
	// Verify appointment exists and belongs to user
	appointment, err := service.appointmentPort.GetAppointment(ctx, dto.AppointmentID)
	if err != nil {
		return utils.ErrorResponse(http.StatusNotFound, errors.New("appointment not found"), context)
	}

	if appointment.PatientID != currentUser.UserID.String() {
		return utils.ErrorResponse(http.StatusForbidden, errors.New("not authorized to cancel this appointment"), context)
	}

	// Verify appointment can be cancelled
	if appointment.Status != db.AppointmentStatusPending && appointment.Status != db.AppointmentStatusConfirmed {
		return utils.ErrorResponse(http.StatusBadRequest, errors.New("appointment cannot be cancelled in its current state"), context)
	}

	// Cancel appointment
	_ = db.CancelAppointmentParams{
		ID:                 dto.AppointmentID,
		CancellationReason: toText(dto.Reason),
		CancelledBy:        toUUID(currentUser.UserID.String()),
		CancellationFee:    toNumeric(0), // Fee could be configured based on business rules
	}

	err = service.appointmentPort.CancelAppointment(ctx, dto.AppointmentID)
	if err != nil {
		return err
	}

	cancelledAppointment, err := service.appointmentPort.GetAppointment(ctx, dto.AppointmentID)
	if err != nil {
		utils.Error("Failed to cancel appointment",
			utils.LogField{Key: "error", Value: err.Error()},
			utils.LogField{Key: "appointment_id", Value: dto.AppointmentID})
		return utils.ErrorResponse(http.StatusInternalServerError, err, context)
	}

	metadata := map[string]interface{}{
		"appointment_id":       appointment.ID,
		"patient_id":           currentUser.UserID.String(),
		"diagnostic_centre_id": appointment.DiagnosticCentreID,
		"reason":               dto.Reason,
	}

	metadataJSON, err := utils.MarshalJSONField(metadata)
	if err != nil {
		utils.Error("Failed to marshal notification metadata",
			utils.LogField{Key: "error", Value: err.Error()})
		return utils.ErrorResponse(http.StatusInternalServerError, err, context)
	}

	_, err = service.notificationRepo.CreateNotification(
		ctx,
		db.CreateNotificationParams{
			UserID:   currentUser.UserID.String(),
			Type:     db.NotificationTypeAPPOINTMENTCANCELLED,
			Title:    dto.Reason,
			Message:  dto.Reason,
			Metadata: metadataJSON,
		},
	)
	if err != nil {
		utils.Error("Failed to create cancel notification",
			utils.LogField{Key: "error", Value: err.Error()},
			utils.LogField{Key: "appointment_id", Value: appointment.ID},
		)
	}

	// Send cancellation email asynchronously
	go service.sendAppointmentCancellationEmail(cancelledAppointment)

	return utils.ResponseMessage(
		http.StatusOK,
		map[string]string{"message": "Appointment cancelled successfully"},
		context,
	)
}

// RescheduleAppointment reschedules an appointment to a new time
func (service *ServicesHandler) RescheduleAppointment(context echo.Context) error {
	ctx := context.Request().Context()
	// Authentication check
	currentUser, err := PrivateMiddlewareContext(context, []db.UserEnum{db.UserEnumPATIENT})
	if err != nil {
		return utils.ErrorResponse(
			http.StatusUnauthorized,
			err, context,
		)
	}

	// Get validated DTO
	dto := context.Get(utils.ValidatedBodyDTO).(*domain.RescheduleAppointmentDTO)

	// Verify appointment exists and belongs to user
	appointment, err := service.appointmentPort.GetAppointment(ctx, dto.AppointmentID)
	if err != nil {
		return utils.ErrorResponse(
			http.StatusNotFound,
			errors.New("appointment not found"),
			context,
		)
	}

	if appointment.PatientID != currentUser.UserID.String() {
		return utils.ErrorResponse(
			http.StatusForbidden,
			errors.New("not authorized to reschedule this appointment"),
			context,
		)
	}

	// Verify appointment can be rescheduled
	if appointment.Status != db.AppointmentStatusPending && appointment.Status != db.AppointmentStatusConfirmed {
		return utils.ErrorResponse(
			http.StatusBadRequest,
			errors.New("appointment cannot be rescheduled in its current state"),
			context,
		)
	}

	// Verify new schedule exists and is valid
	newSchedule, err := service.schedulePort.GetDiagnosticScheduleByCentre(
		ctx,
		db.Get_Diagnsotic_Schedule_By_CentreParams{
			ID:                 dto.NewScheduleID,
			DiagnosticCentreID: appointment.DiagnosticCentreID,
		},
	)
	if err != nil {
		return utils.ErrorResponse(
			http.StatusNotFound,
			errors.New("new schedule not found"),
			context,
		)
	}

	if newSchedule.AcceptanceStatus != db.ScheduleAcceptanceStatusACCEPTED {
		return utils.ErrorResponse(
			http.StatusBadRequest,
			errors.New("new schedule is not accepted"),
			context,
		)
	}

	// Reschedule appointment
	params := db.RescheduleAppointmentParams{
		ID:                 dto.AppointmentID,
		ReschedulingReason: toText(dto.RescheduleReason),
		RescheduledBy:      toUUID(currentUser.UserID.String()),
		ReschedulingFee:    toNumeric(0), // Fee could be configured based on business rules
		ScheduleID:         dto.NewScheduleID,
		AppointmentDate:    toTimestamptz(dto.NewDate),
		TimeSlot:           dto.NewTimeSlot,
	}

	rescheduledAppointment, err := service.appointmentPort.RescheduleAppointment(ctx, params)
	if err != nil {
		utils.Error("Failed to reschedule appointment",
			utils.LogField{Key: "error", Value: err.Error()},
			utils.LogField{Key: "appointment_id", Value: dto.AppointmentID})
		return utils.ErrorResponse(http.StatusInternalServerError, err, context)
	}

	// Send reschedule email asynchronously
	go service.sendAppointmentRescheduleEmail(rescheduledAppointment)

	return utils.ResponseMessage(http.StatusOK, rescheduledAppointment, context)
}

// Helper function to verify and update payment
func (service *ServicesHandler) verifyAndUpdatePayment(
	ctx context.Context,
	providerReference string,
) (*db.Payment, error) {
	// Verify payment with provider
	verificationResponse, err := service.paymentService.VerifyTransaction(providerReference)
	if err != nil {
		utils.Error("Failed to verify transaction",
			utils.LogField{Key: "error", Value: err.Error()},
			utils.LogField{Key: "reference", Value: providerReference})
		return nil, fmt.Errorf("payment verification failed: %w", err)
	}

	if !verificationResponse.Status || verificationResponse.Data.Status != "success" {
		utils.Error("Payment verification returned unsuccessful status",
			utils.LogField{Key: "reference", Value: providerReference},
			utils.LogField{Key: "status", Value: verificationResponse.Data.Status})
		return nil, errors.New("payment verification unsuccessful")
	}

	// Convert payment metadata to JSON with error recovery
	metadataBytes, err := utils.MarshalJSONField(verificationResponse.Data)
	if err != nil {
		utils.Error("Failed to marshal payment metadata, using fallback",
			utils.LogField{Key: "error", Value: err.Error()})
		// Fallback to basic metadata
		metadataBytes = []byte(`{"reference":"` + providerReference + `"}`)
	}

	// Get payment by provider reference
	payment, err := service.paymentPort.GetPaymentByReference(ctx, providerReference)
	if err != nil {
		utils.Error("Failed to get payment by reference",
			utils.LogField{Key: "error", Value: err.Error()},
			utils.LogField{Key: "reference", Value: providerReference})
		return nil, fmt.Errorf("payment not found: %w", err)
	}

	// Update payment status with retries
	var updatedPayment *db.Payment
	for retries := 0; retries < 3; retries++ {
		updatedPayment, err = service.paymentPort.UpdatePaymentStatus(ctx, db.Update_Payment_StatusParams{
			ID:              payment.ID,
			PaymentStatus:   db.PaymentStatus(db.PaymentStatusSuccess),
			TransactionID:   pgtype.Text{String: verificationResponse.Data.Reference, Valid: true},
			PaymentMetadata: metadataBytes,
		})
		if err == nil {
			break
		}
		utils.Warn("Failed to update payment status, retrying...",
			utils.LogField{Key: "error", Value: err.Error()},
			utils.LogField{Key: "retry", Value: retries + 1})
		time.Sleep(time.Duration(retries+1) * 100 * time.Millisecond)
	}
	if err != nil {
		utils.Error("All payment update retries failed",
			utils.LogField{Key: "error", Value: err.Error()},
			utils.LogField{Key: "payment_id", Value: payment.ID})
		return nil, fmt.Errorf("failed to update payment after retries: %w", err)
	}

	utils.Info("Payment verified and updated successfully",
		utils.LogField{Key: "payment_id", Value: updatedPayment.ID})

	return updatedPayment, nil
}

// Helper functions to send appointment emails
func (service *ServicesHandler) sendAppointmentConfirmationEmail(appointment *db.Appointment) {
	ctx := context.Background()
	// Get patient details by email
	patient, err := service.userPort.GetUser(
		ctx,
		appointment.PatientID,
	)
	if err != nil {
		utils.Error("Failed to get patient details for confirmation email",
			utils.LogField{Key: "error", Value: err.Error()})
		return
	}

	// Get centre details
	centre, err := service.diagnosticPort.GetDiagnosticCentre(
		ctx,
		appointment.DiagnosticCentreID,
	)
	if err != nil {
		utils.Error("Failed to get centre details for confirmation email",
			utils.LogField{Key: "error", Value: err.Error()})
		return
	}

	// Get schedule details for test type
	schedule, err := service.schedulePort.GetDiagnosticScheduleByCentre(
		ctx,
		db.Get_Diagnsotic_Schedule_By_CentreParams{
			ID:                 appointment.ScheduleID,
			DiagnosticCentreID: appointment.DiagnosticCentreID,
		},
	)
	if err != nil {
		utils.Error("Failed to get schedule details for confirmation email",
			utils.LogField{Key: "error", Value: err.Error()})
		return
	}

	data := emails.AppointmentEmailData{
		EmailData: emails.EmailData{
			AppName: "Diagnoxix",
		},
		PatientName:     patient.Fullname.String,
		AppointmentID:   appointment.ID,
		AppointmentDate: appointment.AppointmentDate.Time,
		TimeSlot:        appointment.TimeSlot,
		CentreName:      centre.DiagnosticCentreName,
		TestType:        string(schedule.TestType),
		Notes:           appointment.Notes.String,
	}

	// Send email
	if err := service.notificationPort.SendEmail(
		patient.Email.String,
		emails.TitleAppointmentConfirmed,
		emails.TemplateAppointmentConfirmed,
		&data,
	); err != nil {
		utils.Error("Failed to send confirmation email",
			utils.LogField{Key: "error", Value: err.Error()})
	}

	utils.Info("Appointment email sent successfully",
		utils.LogField{Key: "appointment_id", Value: appointment.ID},
	)
}

func (service *ServicesHandler) sendAppointmentCancellationEmail(appointment *db.Appointment) {
	// Get patient details by email
	patient, err := service.userPort.GetUser(context.Background(), appointment.PatientID)
	if err != nil {
		utils.Error("Failed to get patient details for cancellation email",
			utils.LogField{Key: "error", Value: err.Error()})
		return
	}

	// Get centre details
	centre, err := service.diagnosticPort.GetDiagnosticCentre(
		context.Background(),
		appointment.DiagnosticCentreID,
	)
	if err != nil {
		utils.Error("Failed to get centre details for cancellation email",
			utils.LogField{Key: "error", Value: err.Error()})
		return
	}

	data := emails.AppointmentEmailData{
		EmailData: emails.EmailData{
			AppName: "Diagnoxix",
		},
		PatientName:     patient.Fullname.String,
		AppointmentID:   appointment.ID,
		AppointmentDate: appointment.AppointmentDate.Time,
		TimeSlot:        appointment.TimeSlot,
		CentreName:      centre.DiagnosticCentreName,
		Status:          string(appointment.Status),
	}

	if err := service.notificationPort.SendEmail(
		patient.Email.String,
		emails.TitleAppointmentCancelled,
		emails.AppointmentCancellationTemplate,
		&data,
	); err != nil {
		utils.Error("Failed to send cancellation email",
			utils.LogField{Key: "error", Value: err.Error()})
	}
}

func (service *ServicesHandler) sendAppointmentRescheduleEmail(appointment *db.Appointment) {
	// Get patient details by email
	patient, err := service.userPort.GetUser(context.Background(), appointment.PatientID)
	if err != nil {
		utils.Error("Failed to get patient details for reschedule email",
			utils.LogField{Key: "error", Value: err.Error()})
		return
	}

	// Get centre details
	centre, err := service.diagnosticPort.GetDiagnosticCentre(
		context.Background(),
		appointment.DiagnosticCentreID,
	)
	if err != nil {
		utils.Error("Failed to get centre details for reschedule email",
			utils.LogField{Key: "error", Value: err.Error()})
		return
	}

	data := emails.AppointmentEmailData{
		EmailData: emails.EmailData{
			AppName: "Diagnoxix",
		},
		PatientName:     patient.Fullname.String,
		AppointmentID:   appointment.ID,
		AppointmentDate: appointment.AppointmentDate.Time,
		TimeSlot:        appointment.TimeSlot,
		CentreName:      centre.DiagnosticCentreName,
		Status:          string(appointment.Status),
	}

	if err := service.notificationPort.SendEmail(
		patient.Email.String,
		emails.TitleAppointmentReschedule,
		emails.TemplateAppointmentReschedule,
		&data,
	); err != nil {
		utils.Error("Failed to send reschedule email",
			utils.LogField{Key: "error", Value: err.Error()})
	}
}

// notifyDiagnosticCentreOfNewAppointment notifies the diagnostic centre about a new appointment
func (service *ServicesHandler) NotifyDiagnosticCentreOfNewAppointment(
	appointment *db.Appointment,
	centre *db.DiagnosticCentre,
) {
	ctx := context.Background()
	// Get schedule details to get test type and doctor preference
	schedule, err := service.schedulePort.GetDiagnosticScheduleByCentre(
		ctx,
		db.Get_Diagnsotic_Schedule_By_CentreParams{
			ID:                 appointment.ScheduleID,
			DiagnosticCentreID: appointment.DiagnosticCentreID,
		},
	)
	if err != nil {
		utils.Error("Failed to get schedule details for centre notification",
			utils.LogField{Key: "error", Value: err.Error()})
		return
	}

	// Get patient details
	patient, err := service.userPort.GetUserByEmail(
		ctx,
		pgtype.Text{String: appointment.PatientID, Valid: true},
	)
	if err != nil {
		utils.Error("Failed to get patient details for centre notification",
			utils.LogField{Key: "error", Value: err.Error()})
		return
	}

	// Extract contact information
	var contact domain.Contact
	if err := utils.UnmarshalJSONField(centre.Contact, &contact); err != nil {
		utils.Error("Failed to unmarshal centre contact",
			utils.LogField{Key: "error", Value: err.Error()})
		return
	}

	data := emails.StaffNotificationData{
		EmailData: emails.EmailData{
			AppName: "Diagnoxix",
		},
		StaffName:       contact.Email, // Use contact email as staff name
		PatientName:     patient.Fullname.String,
		AppointmentID:   appointment.ID,
		AppointmentDate: appointment.AppointmentDate.Time,
		TimeSlot:        appointment.TimeSlot,
		CentreName:      centre.DiagnosticCentreName,
		TestType:        string(schedule.TestType),
		SpecialNotes:    schedule.Notes.String,
		RequiredAction:  "New appointment confirmation received",
	}

	// Send email to diagnostic centre's primary email
	if err := service.notificationPort.SendEmail(
		contact.Email,
		emails.TitleStaffNotification,
		emails.TemplateStaffNotification,
		&data,
	); err != nil {
		utils.Error("Failed to send centre notification email",
			utils.LogField{Key: "error", Value: err.Error()})
	}

	// If configured, also send SMS notifications to all phone numbers
	for _, phone := range contact.Phone {
		message := fmt.Sprintf(
			"New appointment received for %s on %s at %s. Patient: %s. Test: %s",
			centre.DiagnosticCentreName,
			appointment.AppointmentDate.Time.Format("Jan 2, 2006"),
			appointment.TimeSlot,
			patient.Fullname.String,
			schedule.TestType,
		)
		if err := service.notificationPort.SendSMS(phone, message); err != nil {
			utils.Error("Failed to send SMS notification",
				utils.LogField{Key: "error", Value: err.Error()},
				utils.LogField{Key: "phone", Value: phone})
		}
	}
}
