package services_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/diagnoxix/adapters/config"
	"github.com/diagnoxix/adapters/db"
	"github.com/diagnoxix/core/domain"
	"github.com/diagnoxix/core/services"
	"github.com/diagnoxix/core/utils"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockDiagnosticRepo struct{ mock.Mock }

func (m *MockDiagnosticRepo) GetDiagnosticCentreByManager(ctx context.Context, params db.Get_Diagnostic_Centre_ByManagerParams) (*db.Get_Diagnostic_Centre_ByManagerRow, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*db.Get_Diagnostic_Centre_ByManagerRow), args.Error(1)
}

func (m *MockDiagnosticRepo) GetDiagnosticCentreByOwner(ctx context.Context, params db.Get_Diagnostic_Centre_ByOwnerParams) (*db.Get_Diagnostic_Centre_ByOwnerRow, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*db.Get_Diagnostic_Centre_ByOwnerRow), args.Error(1)
}

func (m *MockDiagnosticRepo) GetDiagnosticCentre(ctx context.Context, id string) (*db.Get_Diagnostic_CentreRow, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*db.Get_Diagnostic_CentreRow), args.Error(1)
}

func (m *MockDiagnosticRepo) CreateDiagnosticCentre(ctx context.Context, params db.Create_Diagnostic_CentreParams) (*db.DiagnosticCentre, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*db.DiagnosticCentre), args.Error(1)
}

func (m *MockDiagnosticRepo) DeleteDiagnosticCentreByOwner(ctx context.Context, params db.Delete_Diagnostic_Centre_ByOwnerParams) (*db.DiagnosticCentre, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*db.DiagnosticCentre), args.Error(1)
}

func (m *MockDiagnosticRepo) GetNearestDiagnosticCentres(ctx context.Context, params db.Get_Nearest_Diagnostic_CentresParams) ([]*db.Get_Nearest_Diagnostic_CentresRow, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*db.Get_Nearest_Diagnostic_CentresRow), args.Error(1)
}

func (m *MockDiagnosticRepo) ListDiagnosticCentresByOwner(ctx context.Context, params db.List_Diagnostic_Centres_ByOwnerParams) ([]*db.List_Diagnostic_Centres_ByOwnerRow, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*db.List_Diagnostic_Centres_ByOwnerRow), args.Error(1)
}

func (m *MockDiagnosticRepo) RetrieveDiagnosticCentres(ctx context.Context, params db.Retrieve_Diagnostic_CentresParams) ([]*db.Retrieve_Diagnostic_CentresRow, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*db.Retrieve_Diagnostic_CentresRow), args.Error(1)
}

func (m *MockDiagnosticRepo) SearchDiagnosticCentres(ctx context.Context, params db.Search_Diagnostic_CentresParams) ([]*db.Search_Diagnostic_CentresRow, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*db.Search_Diagnostic_CentresRow), args.Error(1)
}

func (m *MockDiagnosticRepo) UpdateDiagnosticCentreByOwner(ctx context.Context, params db.Update_Diagnostic_Centre_ByOwnerParams) (*db.DiagnosticCentre, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*db.DiagnosticCentre), args.Error(1)
}

type MockFileRepo struct{ mock.Mock }

func (m *MockFileRepo) UploadFile(ctx context.Context, filePath []byte) (string, error) {
	args := m.Called(ctx, filePath)
	return args.String(0), args.Error(1)
}

func (m *MockFileRepo) SaveFile(filePath string, data []byte) error {
	args := m.Called(filePath, data)
	return args.Error(0)
}

func (m *MockFileRepo) ExtractTextFromImage(filePath string) (map[string]interface{}, error) {
	args := m.Called(filePath)
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockFileRepo) ExtractTextWithMonai(filePath string, someParam string) (string, error) {
	args := m.Called(filePath, someParam)
	return args.String(0), args.Error(1)
}

// Add DeleteFile method to satisfy ports.FileService interface
func (m *MockFileRepo) DeleteFile(filePath string) error {
	args := m.Called(filePath)
	return args.Error(0)
}

type MockRecordRepo struct{ mock.Mock }

func (m *MockRecordRepo) CreateMedicalRecord(ctx context.Context, params db.CreateMedicalRecordParams) (*db.MedicalRecord, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*db.MedicalRecord), args.Error(1)
}

func (m *MockRecordRepo) UpdateMedicalRecord(ctx context.Context, params db.UpdateMedicalRecordByUploaderParams) (*db.MedicalRecord, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*db.MedicalRecord), args.Error(1)
}

func (m *MockRecordRepo) GetMedicalRecord(ctx context.Context, params db.GetMedicalRecordParams) (*db.GetMedicalRecordRow, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*db.GetMedicalRecordRow), args.Error(1)
}

func (m *MockRecordRepo) GetMedicalRecords(ctx context.Context, params db.GetMedicalRecordsParams) ([]*db.GetMedicalRecordsRow, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*db.GetMedicalRecordsRow), args.Error(1)
}

func (m *MockRecordRepo) GetUploaderMedicalRecord(ctx context.Context, params db.GetUploaderMedicalRecordParams) (*db.GetUploaderMedicalRecordRow, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*db.GetUploaderMedicalRecordRow), args.Error(1)
}

func (m *MockRecordRepo) GetUploaderMedicalRecords(ctx context.Context, params db.GetUploaderMedicalRecordsParams) ([]*db.GetUploaderMedicalRecordsRow, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*db.GetUploaderMedicalRecordsRow), args.Error(1)
}

func (m *MockRecordRepo) UpdateFilePath(ctx context.Context, params db.UpdateFilePathParams) (*db.MedicalRecord, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*db.MedicalRecord), args.Error(1)
}

func newRecordTestService(recordRepo *MockRecordRepo) *services.ServicesHandler {
	_ = utils.InitLogger(utils.LogConfig{Level: "error", OutputPath: "stdout", Development: false})
	return services.ServicesAdapter(nil, nil, nil, nil, recordRepo, nil, nil, nil, nil, nil, config.EnvConfiguration{})
}

func TestGetMedicalRecord_Success(t *testing.T) {
	RecordRepo := new(MockRecordRepo)

	uploaderID := uuid.New()
	recordID := uuid.New()
	userID := uuid.New()

	RecordRepo.On("GetMedicalRecord", mock.Anything, mock.MatchedBy(func(params db.GetMedicalRecordParams) bool {
		return params.ID == recordID.String() && params.UserID == userID.String()
	})).Return(&db.GetMedicalRecordRow{
		ID:           recordID.String(),
		UserID:       userID.String(),
		UploaderID:   uploaderID.String(),
		UploaderType: db.UserEnum("DIAGNOSTIC_CENTRE_MANAGER"),
		ScheduleID:   "schedule-id-1",
		Title:        "Test Record 1",
		DocumentType: db.DocumentType("LAB_REPORT"),
		FilePath:     "https://cloud/file1.pdf",
		FileType:     pgtype.Text{String: "pdf", Valid: true},
		ProviderName: pgtype.Text{String: "Provider 1", Valid: true},
		Specialty:    pgtype.Text{String: "Cardiology", Valid: true},
		IsShared:     pgtype.Bool{Bool: true, Valid: true},
		SharedUntil:  pgtype.Timestamp{Time: time.Now().Add(24 * time.Hour), Valid: true},
	}, nil)

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/records/"+recordID.String(), nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("record_id")
	c.SetParamValues(recordID.String())
	c.Set(utils.ValidatedQueryParamDTO, &domain.GetMedicalRecordParamsDTO{RecordID: recordID})

	claims := &domain.JwtCustomClaimsDTO{
		UserID:   userID,
		UserType: db.UserEnumPATIENT,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(72 * time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	c.Set("user", token)

	handler := newRecordTestService(RecordRepo)
	assert.NoError(t, handler.GetMedicalRecord(c))
	assert.Equal(t, http.StatusOK, rec.Code)

	RecordRepo.AssertExpectations(t)
}

func TestGetMedicalRecord_NotFound(t *testing.T) {
	RecordRepo := new(MockRecordRepo)

	recordID := uuid.New()
	userID := uuid.New()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/records/"+recordID.String(), nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("record_id")
	c.SetParamValues(recordID.String())
	c.Set(utils.ValidatedQueryParamDTO, &domain.GetMedicalRecordParamsDTO{RecordID: recordID})

	claims := &domain.JwtCustomClaimsDTO{
		UserID:   userID,
		UserType: db.UserEnumPATIENT,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(72 * time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	c.Set("user", token)

	RecordRepo.On("GetMedicalRecord", mock.Anything, mock.MatchedBy(func(params db.GetMedicalRecordParams) bool {
		return params.ID == recordID.String() && params.UserID == userID.String()
	})).Return(nil, utils.ErrNotFound)

	handler := newRecordTestService(RecordRepo)
	err := handler.GetMedicalRecord(c)
	var httpErr *echo.HTTPError
	assert.ErrorAs(t, err, &httpErr)
	assert.Equal(t, http.StatusNotFound, httpErr.Code)

	RecordRepo.AssertExpectations(t)
}

func TestGetMedicalRecords_Success(t *testing.T) {
	RecordRepo := new(MockRecordRepo)

	uploaderID := uuid.New()
	userID := uuid.New()

	// Mock medical records
	mockRecords := []*db.GetMedicalRecordsRow{
		{
			ID:           "record-id-1",
			UserID:       "user-id-1",
			UploaderID:   uploaderID.String(),
			UploaderType: db.UserEnum("DIAGNOSTIC_CENTRE_MANAGER"),
			ScheduleID:   "schedule-id-1",
			Title:        "Test Record 1",
			DocumentType: db.DocumentType("LAB_REPORT"),
			FilePath:     "https://cloud/file1.pdf",
			FileType:     pgtype.Text{String: "pdf", Valid: true},
			ProviderName: pgtype.Text{String: "Provider 1", Valid: true},
			Specialty:    pgtype.Text{String: "Cardiology", Valid: true},
			IsShared:     pgtype.Bool{Bool: true, Valid: true},
			SharedUntil:  pgtype.Timestamp{Time: time.Now().Add(24 * time.Hour), Valid: true},
		},
		{
			ID:           "record-id-2",
			UserID:       "user-id-2",
			UploaderID:   uploaderID.String(),
			UploaderType: db.UserEnum("DIAGNOSTIC_CENTRE_MANAGER"),
			ScheduleID:   "schedule-id-2",
			Title:        "Test Record 2",
			DocumentType: db.DocumentType("LAB_REPORT"),
			FilePath:     "https://cloud/file2.pdf",
			FileType:     pgtype.Text{String: "pdf", Valid: true},
			ProviderName: pgtype.Text{String: "Provider 2", Valid: true},
			Specialty:    pgtype.Text{String: "Neurology", Valid: true},
			IsShared:     pgtype.Bool{Bool: false, Valid: true},
			SharedUntil:  pgtype.Timestamp{Time: time.Now().Add(48 * time.Hour), Valid: true},
		},
	}

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/records/shared", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set(utils.ValidatedQueryParamDTO, &domain.PaginationQueryDTO{Page: 1, PerPage: 10})

	claims := &domain.JwtCustomClaimsDTO{
		UserID:   userID,
		UserType: db.UserEnumPATIENT,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(72 * time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	c.Set("user", token)

	RecordRepo.On("GetMedicalRecords", mock.Anything, mock.MatchedBy(func(params db.GetMedicalRecordsParams) bool {
		return params.UserID == userID.String() && params.Limit == 10 && params.Offset == 0
	})).Return(mockRecords, nil)

	handler := newRecordTestService(RecordRepo)
	assert.NoError(t, handler.GetMedicalRecords(c))
	assert.Equal(t, http.StatusOK, rec.Code)

	RecordRepo.AssertExpectations(t)
}

func TestGetMedicalRecords_NotFound(t *testing.T) {
	RecordRepo := new(MockRecordRepo)

	userID := uuid.New()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/records/shared", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set(utils.ValidatedQueryParamDTO, &domain.PaginationQueryDTO{Page: 1, PerPage: 10})

	claims := &domain.JwtCustomClaimsDTO{
		UserID:   userID,
		UserType: db.UserEnumPATIENT,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(72 * time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	c.Set("user", token)

	RecordRepo.On("GetMedicalRecords", mock.Anything, mock.MatchedBy(func(params db.GetMedicalRecordsParams) bool {
		return params.UserID == userID.String() && params.Limit == 10 && params.Offset == 0
	})).Return([]*db.GetMedicalRecordsRow{}, nil)

	handler := newRecordTestService(RecordRepo)
	assert.NoError(t, handler.GetMedicalRecords(c))
	assert.Equal(t, http.StatusOK, rec.Code)

	var response struct {
		Data json.RawMessage `json:"data"`
	}
	assert.NoError(t, json.Unmarshal(rec.Body.Bytes(), &response))
	assert.JSONEq(t, "[]", string(response.Data))

	RecordRepo.AssertExpectations(t)
}
