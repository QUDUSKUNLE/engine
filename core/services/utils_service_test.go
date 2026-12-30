package services

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/diagnoxix/adapters/db"
	"github.com/diagnoxix/core/domain"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func TestIsValidLatitude(t *testing.T) {
	tests := []struct {
		lat      float64
		expected bool
	}{
		{0, true},
		{90, true},
		{-90, true},
		{91, false},
		{-91, false},
	}
	for _, tt := range tests {
		if got := isValidLatitude(tt.lat); got != tt.expected {
			t.Errorf("isValidLatitude(%v) = %v; want %v", tt.lat, got, tt.expected)
		}
	}
}

func TestIsValidLongitude(t *testing.T) {
	tests := []struct {
		lon      float64
		expected bool
	}{
		{0, true},
		{180, true},
		{-180, true},
		{181, false},
		{-181, false},
	}
	for _, tt := range tests {
		if got := isValidLongitude(tt.lon); got != tt.expected {
			t.Errorf("isValidLongitude(%v) = %v; want %v", tt.lon, got, tt.expected)
		}
	}
}

func TestGenerateRandomPassword(t *testing.T) {
	pass, err := GenerateRandomPassword(MinPasswordLength)
	if err != nil {
		t.Errorf("GenerateRandomPassword returned error: %v", err)
	}
	if len(pass) != MinPasswordLength {
		t.Errorf("Expected password length %d, got %d", MinPasswordLength, len(pass))
	}
}

func TestGenerateRandomToken(t *testing.T) {
	token := GenerateRandomToken()
	if len(token) != 64 { // 32 bytes hex encoded
		t.Errorf("Expected token length 64, got %d", len(token))
	}
}

func TestParseTime(t *testing.T) {
	cases := []struct {
		input    string
		expected time.Time
	}{
		{"2023-01-01T12:00:00Z", time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)},
		{"2023-01-01 12:00:00", time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)},
		{"invalid", time.Time{}},
	}
	for _, c := range cases {
		got := ParseTime(c.input)
		if !got.Equal(c.expected) {
			t.Errorf("ParseTime(%q) = %v; want %v", c.input, got, c.expected)
		}
	}
}

// MockPaginationParams is a mock for PaginationParams interface

type MockPaginationParams struct {
	limit  int32
	offset int32
}

func (m *MockPaginationParams) GetLimit() int32   { return m.limit }
func (m *MockPaginationParams) GetOffset() int32  { return m.offset }
func (m *MockPaginationParams) SetLimit(l int32)  { m.limit = l }
func (m *MockPaginationParams) SetOffset(o int32) { m.offset = o }

func TestSetDefaultPagination(t *testing.T) {
	m := &MockPaginationParams{limit: 0, offset: -1}
	SetDefaultPagination(m)
	if m.limit != 10 {
		t.Errorf("Expected default limit 10, got %d", m.limit)
	}
	if m.offset != 0 {
		t.Errorf("Expected default offset 0, got %d", m.offset)
	}
}

func TestServiceConversionsAndUserTypes(t *testing.T) {
	tests := []struct {
		name string
		got  bool
		want bool
	}{
		{"allowed type", isValidUserType([]db.UserEnum{db.UserEnumPATIENT}, db.UserEnumPATIENT), true},
		{"disallowed type", isValidUserType([]db.UserEnum{db.UserEnumPATIENT}, db.UserEnumDIAGNOSTICCENTREMANAGER), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Fatalf("got %v, want %v", tt.got, tt.want)
			}
		})
	}

	if got := convertUserTypesToStrings([]db.UserEnum{db.UserEnumPATIENT, db.UserEnumDIAGNOSTICCENTREOWNER}); len(got) != 2 || got[0] != "PATIENT" || got[1] != "DIAGNOSTIC_CENTRE_OWNER" {
		t.Fatalf("convertUserTypesToStrings() = %#v", got)
	}

	if got := toUUID("not-a-uuid"); got.Valid {
		t.Fatalf("toUUID(invalid) = %#v, want invalid UUID", got)
	}
	id := uuid.New()
	if got := toUUID(id.String()); !got.Valid || got.Bytes != id {
		t.Fatalf("toUUID(valid) = %#v, want %s", got, id)
	}
	if got := toText(""); got.Valid {
		t.Fatalf("toText(empty) = %#v, want invalid text", got)
	}
	if got := toText("hello"); !got.Valid || got.String != "hello" {
		t.Fatalf("toText(value) = %#v", got)
	}
	now := time.Now()
	if got := toTimestamptz(now); !got.Valid || !got.Time.Equal(now) {
		t.Fatalf("toTimestamptz() = %#v", got)
	}
	if got := toNumeric(42.5); !got.Valid || got.Int == nil {
		t.Fatalf("toNumeric() = %#v", got)
	}
}

func TestBuildTestPrice(t *testing.T) {
	if _, err := buildTestPrice(nil, "centre-1"); err == nil {
		t.Fatal("buildTestPrice(nil) expected an error")
	}
	if _, err := buildTestPrice(&domain.CreateDiagnosticDTO{}, "centre-1"); err == nil {
		t.Fatal("buildTestPrice(empty tests) expected an error")
	}

	params, err := buildTestPrice(&domain.CreateDiagnosticDTO{
		AvailableTests: []domain.TestPrices{
			{TestType: "BLOOD_TEST", Price: 1250},
			{TestType: "", Price: 900},
			{TestType: "URINE_TEST", Price: 0},
			{TestType: "X_RAY", Price: 2000},
		},
	}, "centre-1")
	if err != nil {
		t.Fatalf("buildTestPrice() error = %v", err)
	}
	if len(params.Column1) != 2 || params.Column1[0] != "centre-1" || params.Column1[1] != "centre-1" ||
		params.Column2[0] != "BLOOD_TEST" || params.Column2[1] != "X_RAY" ||
		params.Column3[0] != 1250 || params.Column3[1] != 2000 ||
		params.Column4[0] != "NGN" || params.Column4[1] != "NGN" ||
		!params.Column5[0] || !params.Column5[1] {
		t.Fatalf("buildTestPrice() = %#v", params)
	}
}

func TestBuildDiagnosticCentreDatabaseParams(t *testing.T) {
	adminID := uuid.New()
	create := &domain.CreateDiagnosticDTO{
		DiagnosticCentreName: "Example Diagnostic Centre",
		Latitude:             6.5,
		Longitude:            3.4,
		Address:              domain.Address{Street: "1 Main St", City: "Lagos", State: "Lagos", Country: "Nigeria"},
		Contact:              domain.Contact{Phone: []string{"+2348000000000"}, Email: "clinic@example.com"},
		Doctors:              []db.Doctor{db.Doctor("Male")},
		AvailableTests:       []domain.TestPrices{{TestType: "BLOOD_TEST", Price: 1000}},
		AdminID:              adminID,
	}
	params, err := buildCreateDiagnosticCentreParams(create)
	if err != nil {
		t.Fatalf("buildCreateDiagnosticCentreParams() error = %v", err)
	}
	if params.DiagnosticCentreName != create.DiagnosticCentreName ||
		!params.Latitude.Valid || params.Latitude.Float64 != create.Latitude ||
		!params.Longitude.Valid || params.Longitude.Float64 != create.Longitude ||
		len(params.Doctors) != 1 || params.Doctors[0] != "Male" ||
		len(params.AvailableTests) != 1 || params.AvailableTests[0] != "BLOOD_TEST" {
		t.Fatalf("create params = %#v", params)
	}
	var address domain.Address
	if err := json.Unmarshal(params.Address, &address); err != nil || address != create.Address {
		t.Fatalf("create address = %#v, error = %v", address, err)
	}

	update := &domain.UpdateDiagnosticBodyDTO{
		DiagnosticCentreName: "Updated Diagnostic Centre",
		Latitude:             -10,
		Longitude:            15,
		Address:              create.Address,
		Contact:              create.Contact,
		Doctors:              []string{"Female"},
		AvailableTests:       []domain.TestPrices{{TestType: "URINE_TEST", Price: 1500}},
		ADMINID:              adminID,
	}
	updated, err := buildUpdateDiagnosticCentreByOwnerParams(update)
	if err != nil {
		t.Fatalf("buildUpdateDiagnosticCentreByOwnerParams() error = %v", err)
	}
	if updated.DiagnosticCentreName != update.DiagnosticCentreName ||
		!updated.AdminID.Valid || updated.AdminID.Bytes != adminID ||
		len(updated.Doctors) != 1 || updated.Doctors[0] != "Female" ||
		len(updated.AvailableTests) != 1 || updated.AvailableTests[0] != "URINE_TEST" {
		t.Fatalf("update params = %#v", updated)
	}
	update.ADMINID = uuid.Nil
	updated, err = buildUpdateDiagnosticCentreByOwnerParams(update)
	if err != nil {
		t.Fatalf("buildUpdateDiagnosticCentreByOwnerParams(nil admin) error = %v", err)
	}
	if updated.AdminID.Valid {
		t.Fatalf("empty admin ID should be invalid: %#v", updated.AdminID)
	}
}

func TestBuildDiagnosticCentreResponseFromRow(t *testing.T) {
	row := &db.List_Diagnostic_Centres_ByOwnerRow{
		ID:                   "centre-1",
		DiagnosticCentreName: "Example Diagnostic Centre",
		Address:              []byte(`{"street":"1 Main St","city":"Lagos","state":"Lagos","country":"Nigeria"}`),
		Contact:              []byte(`{"phone":["+2348000000000"],"email":"clinic@example.com"}`),
		TestPrices:           []byte(`[{"test_type":"BLOOD_TEST","price":1500}]`),
	}
	got, err := buildDiagnosticCentreResponseFromRow(row)
	if err != nil {
		t.Fatalf("buildDiagnosticCentreResponseFromRow() error = %v", err)
	}
	if got["diagnostic_centre_id"] != row.ID || got["diagnostic_centre_name"] != row.DiagnosticCentreName {
		t.Fatalf("basic response fields = %#v", got)
	}
	if _, ok := got["address"].(domain.Address); !ok {
		t.Fatalf("address type = %T, want domain.Address", got["address"])
	}
	if prices, ok := got["test_prices"].([]domain.TestPrices); !ok || len(prices) != 1 || prices[0].Price != 1500 {
		t.Fatalf("test prices = %#v", got["test_prices"])
	}

	row.Contact = []byte("{")
	if _, err := buildDiagnosticCentreResponseFromRow(row); err == nil {
		t.Fatal("malformed contact JSON should fail")
	}
}

func TestJWTAndCurrentUserHelpers(t *testing.T) {
	t.Setenv("JWT_SECRET_KEY", "")
	if _, err := GenerateToken(domain.CurrentUserDTO{}); !errors.Is(err, ErrMissingSecretKey) {
		t.Fatalf("GenerateToken() without secret error = %v", err)
	}

	t.Setenv("JWT_SECRET_KEY", "test-secret")
	t.Setenv("JWT_EXPIRATION_HOURS", "2")
	user := domain.CurrentUserDTO{UserID: uuid.New(), DiagnosticID: uuid.New(), UserType: db.UserEnumPATIENT}
	tokenString, err := GenerateToken(user)
	if err != nil {
		t.Fatalf("GenerateToken() error = %v", err)
	}
	token, err := jwt.ParseWithClaims(tokenString, &domain.JwtCustomClaimsDTO{}, func(token *jwt.Token) (interface{}, error) {
		return []byte("test-secret"), nil
	})
	if err != nil {
		t.Fatalf("parse generated token: %v", err)
	}
	claims := token.Claims.(*domain.JwtCustomClaimsDTO)
	if claims.UserID != user.UserID || claims.DiagnosticID != user.DiagnosticID || claims.UserType != user.UserType {
		t.Fatalf("generated token claims = %#v", claims)
	}

	ctx, _ := newServiceTestContext(http.MethodGet, "/", "")
	if _, err := CurrentUser(ctx); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("CurrentUser() without token error = %v", err)
	}
	setServiceTestUser(ctx, string(db.UserEnumPATIENT))
	current, err := CurrentUser(ctx)
	if err != nil || current.UserType != db.UserEnumPATIENT {
		t.Fatalf("CurrentUser() = %#v, error = %v", current, err)
	}
	allowed, err := PrivateMiddlewareContext(ctx, []db.UserEnum{db.UserEnumPATIENT})
	if err != nil || allowed.UserID != current.UserID {
		t.Fatalf("PrivateMiddlewareContext(allowed) = %#v, error = %v", allowed, err)
	}
	if _, err := PrivateMiddlewareContext(ctx, []db.UserEnum{db.UserEnumDIAGNOSTICCENTREOWNER}); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("PrivateMiddlewareContext(disallowed) error = %v", err)
	}

	ctx.Set("user", jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"sub": "user-1"}))
	if _, err := CurrentUser(ctx); !errors.Is(err, ErrInvalidClaims) {
		t.Fatalf("CurrentUser() with wrong claims error = %v", err)
	}
}

func TestRandomTokenAndPasswordConstraints(t *testing.T) {
	if password, err := GenerateRandomPassword(MinPasswordLength - 1); err == nil || password != "" {
		t.Fatalf("short password = %q, error = %v", password, err)
	}
	token, err := generateResetToken()
	if err != nil {
		t.Fatalf("generateResetToken() error = %v", err)
	}
	decoded, err := hex.DecodeString(token)
	if err != nil || len(decoded) != 32 {
		t.Fatalf("reset token = %q, decoded bytes = %d, error = %v", token, len(decoded), err)
	}
}
