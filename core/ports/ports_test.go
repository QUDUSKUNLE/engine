package ports

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestPortDataJSON(t *testing.T) {
	tests := []struct {
		name  string
		value any
		new   func() any
		want  string
	}{
		{
			name: "NLPResult",
			value: NLPResult{
				CBC:        map[string]float64{"WBC": 7.2},
				Lipid:      map[string]float64{"HDL": 60},
				Units:      map[string]string{"WBC": "10^9/L"},
				Entities:   []Entity{{Label: "WBC", Value: "7.2", Unit: "10^9/L", Raw: "WBC 7.2", Score: 0.98}},
				Confidence: 0.98,
				Notes:      "normal",
			},
			new:  func() any { return &NLPResult{} },
			want: `{"cbc":{"WBC":7.2},"lipid":{"HDL":60},"units":{"WBC":"10^9/L"},"entities":[{"Label":"WBC","Value":"7.2","Unit":"10^9/L","Raw":"WBC 7.2","Score":0.98}],"confidence":0.98,"notes":"normal"}`,
		},
		{
			name:  "NLPResult omits empty optional fields",
			value: NLPResult{},
			new:   func() any { return &NLPResult{} },
			want:  `{"confidence":0}`,
		},
		{
			name:  "OCRWord",
			value: OCRWord{Text: "positive", BBox: [4]int{1, 2, 30, 40}, Confidence: 99},
			new:   func() any { return &OCRWord{} },
			want:  `{"text":"positive","bbox":[1,2,30,40],"confidence":99}`,
		},
		{
			name:  "WhatsAppInteractiveButton",
			value: WhatsAppInteractiveButton{ID: "confirm", Title: "Confirm"},
			new:   func() any { return &WhatsAppInteractiveButton{} },
			want:  `{"id":"confirm","title":"Confirm"}`,
		},
		{
			name: "WhatsAppInteractiveReply",
			value: WhatsAppInteractiveReply{
				Header: "Appointment",
				Body:   "Confirm your appointment?",
				Footer: "Reply below",
				Buttons: []WhatsAppInteractiveButton{
					{ID: "yes", Title: "Yes"},
					{ID: "no", Title: "No"},
				},
			},
			new:  func() any { return &WhatsAppInteractiveReply{} },
			want: `{"header":"Appointment","body":"Confirm your appointment?","footer":"Reply below","buttons":[{"id":"yes","title":"Yes"},{"id":"no","title":"No"}]}`,
		},
		{
			name:  "WhatsAppInteractiveReply omits empty optional fields",
			value: WhatsAppInteractiveReply{Body: "Continue?", Buttons: []WhatsAppInteractiveButton{}},
			new:   func() any { return &WhatsAppInteractiveReply{} },
			want:  `{"body":"Continue?","buttons":[]}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded, err := json.Marshal(tt.value)
			if err != nil {
				t.Fatalf("json.Marshal() error = %v", err)
			}
			if string(encoded) != tt.want {
				t.Fatalf("json.Marshal() = %s, want %s", encoded, tt.want)
			}

			decoded := tt.new()
			if err := json.Unmarshal(encoded, decoded); err != nil {
				t.Fatalf("json.Unmarshal() error = %v", err)
			}
			want := reflect.New(reflect.TypeOf(tt.value))
			want.Elem().Set(reflect.ValueOf(tt.value))
			if !reflect.DeepEqual(decoded, want.Interface()) {
				t.Fatalf("JSON round trip = %#v, want %#v", decoded, want.Interface())
			}
		})
	}
}
