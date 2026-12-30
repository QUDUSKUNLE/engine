package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/diagnoxix/core/domain"
)

type aiTestTransport struct {
	target string
	base   http.RoundTripper
}

func (transport aiTestTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	target, err := url.Parse(transport.target)
	if err != nil {
		return nil, err
	}
	request = request.Clone(request.Context())
	request.URL.Scheme = target.Scheme
	request.URL.Host = target.Host
	request.Host = target.Host
	return transport.base.RoundTrip(request)
}

func TestAIResponseParsers(t *testing.T) {
	ai := &AIService{}
	tests := []struct {
		name     string
		response string
		parse    func(string) (any, error)
		check    func(*testing.T, any)
	}{
		{
			name:     "lab interpretation",
			response: "analysis: ```json\n{\"summary\":\"mostly normal\",\"abnormal_results\":[{\"test_name\":\"glucose\",\"value\":\"130\",\"severity\":\"mild\"}],\"recommendations\":[\"follow up\"],\"urgency_level\":\"low\",\"follow_up_required\":true,\"detailed_analysis\":{\"glucose\":{\"status\":\"abnormal\"}}}\n```",
			parse:    func(s string) (any, error) { return ai.parseLabInterpretation(s) },
			check: func(t *testing.T, got any) {
				result := got.(*LabInterpretation)
				if result.Summary != "mostly normal" || !result.FollowUpRequired || result.AbnormalResults[0].TestName != "glucose" || result.DetailedAnalysis["glucose"].Status != "abnormal" {
					t.Fatalf("unexpected lab interpretation: %#v", result)
				}
			},
		},
		{
			name:     "symptom analysis",
			response: `{"possible_conditions":[{"name":"flu","probability":"medium","symptoms":["fever"]}],"urgency_level":"low","recommendations":["rest"],"red_flags":["breathing difficulty"],"next_steps":["call clinician"]}`,
			parse:    func(s string) (any, error) { return ai.parseSymptomAnalysis(s) },
			check: func(t *testing.T, got any) {
				result := got.(*SymptomAnalysis)
				if len(result.PossibleConditions) != 1 || result.PossibleConditions[0].Name != "flu" || result.RedFlags[0] != "breathing difficulty" {
					t.Fatalf("unexpected symptom analysis: %#v", result)
				}
			},
		},
		{
			name:     "medical image analysis",
			response: `{"image_type":"x-ray","body_part":"chest","findings":[{"finding":"opacity","location":"left lung","confidence":0.9}],"abnormalities":[{"type":"opacity","location":"left lung"}],"measurements":[{"parameter":"size","value":"2","unit":"cm","normal":false}],"recommendations":["review"],"urgency_level":"medium","confidence":0.8,"requires_review":true}`,
			parse:    func(s string) (any, error) { return ai.parseMedicalImageAnalysis(s) },
			check: func(t *testing.T, got any) {
				result := got.(*MedicalImageAnalysis)
				if result.ImageType != "x-ray" || len(result.Findings) != 1 || !result.RequiresReview {
					t.Fatalf("unexpected image analysis: %#v", result)
				}
			},
		},
		{
			name:     "anomaly detection",
			response: `{"anomalies_detected":true,"anomalies":[{"data_point":"glucose","value":132,"expected_range":"70-100","severity":"moderate"}],"overall_risk":"medium","recommendations":["repeat test"],"confidence":0.9,"data_quality":"good"}`,
			parse:    func(s string) (any, error) { return ai.parseAnomalyDetectionResult(s) },
			check: func(t *testing.T, got any) {
				result := got.(*AnomalyDetectionResult)
				if !result.AnomaliesDetected || result.Anomalies[0].Value != "132" || result.OverallRisk != "medium" {
					t.Fatalf("unexpected anomaly result: %#v", result)
				}
			},
		},
		{
			name:     "lab package",
			response: `{"package_type":"annual","overall_assessment":"stable","key_findings":[{"category":"blood","finding":"normal"}],"system_analysis":{"cardiovascular":{"system":"cardiovascular","status":"normal"}},"correlations":[{"tests":["a","b"],"relationship":"related"}],"recommendations":["continue"],"follow_up_tests":["none"],"risk_factors":[]}`,
			parse:    func(s string) (any, error) { return ai.parseLabPackageAnalysis(s) },
			check: func(t *testing.T, got any) {
				result := got.(*LabPackageAnalysis)
				if result.PackageType != "annual" || result.SystemAnalysis["cardiovascular"].Status != "normal" || len(result.Correlations) != 1 {
					t.Fatalf("unexpected lab package analysis: %#v", result)
				}
			},
		},
		{
			name:     "automated report",
			response: `{"report_id":"ignored","report_type":"lab","patient_summary":"summary","executive_summary":"overview","detailed_findings":[{"title":"results","content":"fine"}],"recommendations":["follow up"],"conclusions":"stable","metadata":{"review_required":true},"generated_at":"ignored"}`,
			parse:    func(s string) (any, error) { return ai.parseAutomatedReport(s) },
			check: func(t *testing.T, got any) {
				result := got.(*AutomatedReport)
				if result.ReportID == "" || result.ReportID == "ignored" || result.ReportType != "lab" || len(result.DetailedFindings) != 1 {
					t.Fatalf("unexpected automated report: %#v", result)
				}
				if _, err := time.Parse(time.RFC3339, result.GeneratedAt); err != nil {
					t.Fatalf("generated timestamp is not RFC3339: %q", result.GeneratedAt)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.parse(tt.response)
			if err != nil {
				t.Fatalf("parse returned error: %v", err)
			}
			tt.check(t, got)
		})
	}
}

func TestAIResponseParsersRejectMissingOrMalformedJSON(t *testing.T) {
	ai := &AIService{}
	parsers := map[string]func(string) error{
		"lab": func(s string) error { _, err := ai.parseLabInterpretation(s); return err },
		"symptoms": func(s string) error {
			_, err := ai.parseSymptomAnalysis(s)
			return err
		},
		"image": func(s string) error { _, err := ai.parseMedicalImageAnalysis(s); return err },
		"anomaly": func(s string) error {
			_, err := ai.parseAnomalyDetectionResult(s)
			return err
		},
		"package": func(s string) error { _, err := ai.parseLabPackageAnalysis(s); return err },
		"report":  func(s string) error { _, err := ai.parseAutomatedReport(s); return err },
	}
	for name, parse := range parsers {
		t.Run(name, func(t *testing.T) {
			if err := parse("plain text without a JSON object"); err == nil {
				t.Fatal("expected an error for a response without JSON")
			}
			if err := parse(`{"value":,}`); err == nil {
				t.Fatal("expected an error for malformed JSON")
			}
		})
	}
}

func TestAIPromptGeneration(t *testing.T) {
	ai := &AIService{}
	labPrompt := ai.buildLabInterpretationPrompt(domain.LabTest{
		PatientID: "patient-17", TestName: "CBC",
		Results:         map[string]string{"hemoglobin": "10"},
		ReferenceRanges: map[string]string{"hemoglobin": "12-16"},
	})
	for _, want := range []string{"patient-17", "CBC", "hemoglobin: 10", "Reference: 12-16", "professional medical consultation"} {
		if !strings.Contains(labPrompt, want) {
			t.Errorf("lab prompt missing %q", want)
		}
	}

	symptomPrompt := ai.buildSymptomAnalysisPrompt([]string{"fever", "cough"}, 31, "female")
	for _, want := range []string{"31-year-old female", "fever, cough", "professional medical evaluation"} {
		if !strings.Contains(symptomPrompt, want) {
			t.Errorf("symptom prompt missing %q", want)
		}
	}

	imagePrompt := ai.buildMedicalImagePrompt("https://image.test/chest.png", "x-ray", "chest", 41, "other")
	for _, want := range []string{"x-ray", "chest", "41", "https://image.test/chest.png", "radiologist review"} {
		if !strings.Contains(imagePrompt, want) {
			t.Errorf("image prompt missing %q", want)
		}
	}

	anomalyPrompt := ai.buildAnomalyDetectionPrompt([]float64{1.2, 3.4}, "blood pressure", PatientProfile{
		Age: 50, Gender: "male", MedicalHistory: []string{"hypertension"}, Medications: []string{"medicine"},
	})
	for _, want := range []string{"blood pressure", "Age: 50", "hypertension", "medicine", "[1.2 3.4]"} {
		if !strings.Contains(anomalyPrompt, want) {
			t.Errorf("anomaly prompt missing %q", want)
		}
	}

	packagePrompt := ai.buildLabPackagePrompt(LabPackageData{
		PackageType: "annual", PatientProfile: PatientProfile{Age: 40, Gender: "female"},
		TestResults:     map[string]interface{}{"glucose": 95},
		ReferenceRanges: map[string]string{"glucose": "70-100"},
	})
	for _, want := range []string{"annual", "Age: 40", "glucose: 95", "Reference: 70-100"} {
		if !strings.Contains(packagePrompt, want) {
			t.Errorf("package prompt missing %q", want)
		}
	}

	reportPrompt := ai.buildAutomatedReportPrompt(ReportGenerationData{
		ReportType: "discharge", ReportPurpose: "continuity", TargetAudience: "clinician",
		PatientInfo:  PatientProfile{Age: 62, Gender: "male"},
		TestResults:  []TestResult{{TestName: "potassium", Value: "4", Unit: "mmol/L", ReferenceRange: "3.5-5", Status: "normal"}},
		ClinicalData: map[string]interface{}{"ward": "north"},
	})
	for _, want := range []string{"discharge", "continuity", "clinician", "Age: 62", "potassium: 4 mmol/L", "north"} {
		if !strings.Contains(reportPrompt, want) {
			t.Errorf("report prompt missing %q", want)
		}
	}
}

func TestCallOpenAI(t *testing.T) {
	tests := []struct {
		name     string
		status   int
		body     string
		want     string
		wantErr  string
		checkReq bool
	}{
		{name: "success sends request and extracts content", status: http.StatusOK, body: `{"choices":[{"message":{"role":"assistant","content":"analysis result"}}]}`, want: "analysis result", checkReq: true},
		{name: "API error includes status and body", status: http.StatusBadGateway, body: `{"error":"unavailable"}`, wantErr: "status 502"},
		{name: "invalid response JSON", status: http.StatusOK, body: `{`, wantErr: "failed to decode response"},
		{name: "no choices", status: http.StatusOK, body: `{"choices":[]}`, wantErr: "no response choices"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tt.checkReq {
					if r.Method != http.MethodPost || r.URL.Path != "/v1/chat/completions" {
						t.Errorf("request = %s %s", r.Method, r.URL.Path)
					}
					if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
						t.Errorf("Authorization = %q", got)
					}
					var request OpenAIRequest
					if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
						t.Errorf("decode request: %v", err)
					}
					if request.Model != "gpt-4o-mini" || request.Temperature != 0.3 || request.MaxTokens != 1500 ||
						len(request.Messages) != 2 || request.Messages[0].Role != "system" ||
						request.Messages[0].Content != "test system" || request.Messages[1].Content != "test prompt" {
						t.Errorf("unexpected OpenAI request: %#v", request)
					}
				}
				w.WriteHeader(tt.status)
				_, _ = fmt.Fprint(w, tt.body)
			}))
			defer server.Close()

			ai := &AIService{openAIKey: "test-key"}
			previousClient := ai.client
			serverClient := server.Client()
			ai.client = &http.Client{Transport: aiTestTransport{
				target: server.URL,
				base:   serverClient.Transport,
			}}
			defer func() { ai.client = previousClient }()

			got, err := ai.callOpenAI(context.Background(), "test prompt", "test system")
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("callOpenAI() error = %v, want text %q", err, tt.wantErr)
				}
				return
			}
			if err != nil || got != tt.want {
				t.Fatalf("callOpenAI() = %q, %v; want %q, nil", got, err, tt.want)
			}
		})
	}
}

func TestCallOpenAITransportError(t *testing.T) {
	ai := &AIService{client: &http.Client{}}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := ai.callOpenAI(ctx, "prompt", "system")
	if err == nil || !strings.Contains(err.Error(), "failed to make request") || !errors.Is(err, context.Canceled) {
		t.Fatalf("transport error = %v", err)
	}
}

func TestFlexibleValueUnmarshalJSON(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
		err  bool
	}{
		{name: "string", raw: `"text"`, want: "text"},
		{name: "integer", raw: `42`, want: "42"},
		{name: "decimal", raw: `-3.25`, want: "-3.25"},
		{name: "object rejected", raw: `{"value":1}`, err: true},
		{name: "array rejected", raw: `[1]`, err: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got FlexibleValue
			err := json.Unmarshal([]byte(tt.raw), &got)
			if tt.err {
				if err == nil {
					t.Fatalf("unmarshal(%s) expected error", tt.raw)
				}
				var directErr error
				directErr = (&got).UnmarshalJSON([]byte(tt.raw))
				if directErr == nil || !strings.Contains(directErr.Error(), "neither string nor number") {
					t.Fatalf("UnmarshalJSON error = %v", directErr)
				}
				return
			}
			if err != nil || string(got) != tt.want {
				t.Fatalf("unmarshal(%s) = %q, %v; want %q", tt.raw, got, err, tt.want)
			}
		})
	}
}

func TestAIServiceMethodsWrapCallAndParseErrors(t *testing.T) {
	t.Run("call failure", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "local test failure", http.StatusServiceUnavailable)
		}))
		defer server.Close()
		serverClient := server.Client()
		ai := &AIService{client: &http.Client{Transport: aiTestTransport{
			target: server.URL,
			base:   serverClient.Transport,
		}}}
		_, err := ai.AnalyzeSymptoms(context.Background(), domain.SymptomAnalysisRequest{Symptoms: []string{"cough"}, Age: 20, Gender: "female"})
		if err == nil || !strings.Contains(err.Error(), "symptom analysis failed") {
			t.Fatalf("AnalyzeSymptoms error = %v", err)
		}
	})

	t.Run("parse failure", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = fmt.Fprint(w, `{"choices":[{"message":{"content":"not JSON"}}]}`)
		}))
		defer server.Close()
		serverClient := server.Client()
		ai := &AIService{client: &http.Client{Transport: aiTestTransport{
			target: server.URL,
			base:   serverClient.Transport,
		}}}
		ai.openAIKey = "test-key"
		_, err := ai.InterpretLabResults(context.Background(), domain.LabTest{TestName: "CBC"})
		if err == nil || !strings.Contains(err.Error(), "failed to parse AI response") {
			t.Fatalf("InterpretLabResults error = %v", err)
		}
	})

}
