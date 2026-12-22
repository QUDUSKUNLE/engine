package domain

import (
	"testing"

	"github.com/go-playground/validator/v10"
)

func TestDiagnosticInvestigationTestTypes(t *testing.T) {
	testTypes := []string{
		"ABDOMINAL_ULTRASOUND", "BREAST_ULTRASOUND", "GYNAECOLOGICAL_ULTRASOUND",
		"MUSCULOSKELETAL_ULTRASOUND", "OBSTETRICAL_ULTRASOUND", "OCULAR_ULTRASOUND",
		"PELVIC_ULTRASOUND", "PROSTATE_ULTRASOUND", "SCROTAL_ULTRASOUND",
		"SONOHYSTEROGRAPHY", "THYROID_ULTRASOUND", "TRANSVAGINAL_ULTRASOUND",
		"ULTRASOUND_GUIDED_BIOPSY", "VASCULAR_ULTRASOUND",
		"BARIUM_STUDIES_SWALLOW_FOLLOW_THROUGH_MEAL_ENEMA", "FISTULOGRAPHY",
		"HYSTEROSALPINGOGRAPHY", "IVU", "RETROGRADE_URETHROCYSTOGRAPHY",
		"MICTURATING_VOIDING_CYSTOURETHROGRAPHY", "BODY_MRI", "BREAST_MRI",
		"CARDIAC_MRI", "CHEST_MRI", "HEAD_MRI", "MRI_ANGIOGRAPHY",
		"MUSCULOSKELETAL_MRI", "PROSTATE_MRI", "SPINE_MRI", "ABDOMINAL_CT",
		"CARDIAC_CT", "CHEST_CT", "CORONARY_CTA", "CRANIAL_CT", "CT_ANGIOGRAPHY",
		"PELVIC_CT", "PHARYNGEAL_CT", "SINUS_CT", "SPINE_CT",
	}

	validate := validator.New(validator.WithRequiredStructEnabled())
	for _, testType := range testTypes {
		t.Run(testType, func(t *testing.T) {
			err := validate.Struct(TestPrices{TestType: testType, Price: 500})
			if err != nil {
				t.Fatalf("expected %s to be accepted: %v", testType, err)
			}
		})
	}
}
