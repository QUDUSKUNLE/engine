package domain

import (
	"github.com/diagnoxix/adapters/db"
	"github.com/google/uuid"
)

type (
	CreateScheduleDTO struct {
		UserID                   string                      `json:"user_id" validate:"omitempty"`
		DiagnosticCentreID       uuid.UUID                   `json:"diagnostic_centre_id" validate:"uuid" required:"true"`
		ScheduleTime             string                      `json:"schedule_time" validate:"datetime=2006-01-02T15:04:05.000Z07:00,required"`
		TestType                 string                      `json:"test_type" validate:"oneof=BLOOD_TEST URINE_TEST X_RAY MRI CT_SCAN ULTRASOUND ECG COVID_TEST DNA_TEST ALLERGY_TEST GENETIC_TEST OTHER EEG BIOPSY SKIN_TEST IMMUNOLOGY_TEST HORMONE_TEST VIRAL_TEST BACTERIAL_TEST PARASITIC_TEST FUNGAL_TEST MOLECULAR_TEST TOXICOLOGY_TEST ECHO COVID_19_TEST BLOOD_SUGAR_TEST LIPID_PROFILE HEMOGLOBIN_TEST THYROID_TEST LIVER_FUNCTION_TEST KIDNEY_FUNCTION_TEST URIC_ACID_TEST VITAMIN_D_TEST VITAMIN_B12_TEST HEMOGRAM COMPLETE_BLOOD_COUNT BLOOD_GROUPING HEPATITIS_B_TEST HEPATITIS_C_TEST HIV_TEST MALARIA_TEST DENGUE_TEST TYPHOID_TEST COVID_19_ANTIBODY_TEST COVID_19_RAPID_ANTIGEN_TEST COVID_19_RT_PCR_TEST PREGNANCY_TEST ABDOMINAL_ULTRASOUND BREAST_ULTRASOUND GYNAECOLOGICAL_ULTRASOUND MUSCULOSKELETAL_ULTRASOUND OBSTETRICAL_ULTRASOUND OCULAR_ULTRASOUND PELVIC_ULTRASOUND PROSTATE_ULTRASOUND SCROTAL_ULTRASOUND SONOHYSTEROGRAPHY THYROID_ULTRASOUND TRANSVAGINAL_ULTRASOUND ULTRASOUND_GUIDED_BIOPSY VASCULAR_ULTRASOUND BARIUM_STUDIES_SWALLOW_FOLLOW_THROUGH_MEAL_ENEMA FISTULOGRAPHY HYSTEROSALPINGOGRAPHY IVU RETROGRADE_URETHROCYSTOGRAPHY MICTURATING_VOIDING_CYSTOURETHROGRAPHY BODY_MRI BREAST_MRI CARDIAC_MRI CHEST_MRI HEAD_MRI MRI_ANGIOGRAPHY MUSCULOSKELETAL_MRI PROSTATE_MRI SPINE_MRI ABDOMINAL_CT CARDIAC_CT CHEST_CT CORONARY_CTA CRANIAL_CT CT_ANGIOGRAPHY PELVIC_CT PHARYNGEAL_CT SINUS_CT SPINE_CT,required"`
		Doctor                   db.Doctor                   `json:"doctor" validate:"oneof=Male Female,required"`
		Notes                    string                      `json:"notes"`
		ScheduleAcceptanceStatus db.ScheduleAcceptanceStatus `json:"acceptance_status" validate:"omitempty,oneof=PENDING ACCEPTED REJECTED"`
	}
	UpdateScheduleDTO struct {
		UserID             string            `json:"user_id" validate:"omitempty"`
		DiagnosticCentreID uuid.UUID         `json:"diagnostic_centre_id" validate:"uuid"`
		ScheduleTime       string            `json:"schedule_time" validate:"datetime=2006-01-02T15:04:05Z07:00" required:"true"`
		TestType           string            `json:"test_type" validate:"oneof=BLOOD_TEST URINE_TEST X_RAY MRI CT_SCAN ULTRASOUND ECG COVID_TEST DNA_TEST ALLERGY_TEST GENETIC_TEST OTHER EEG BIOPSY SKIN_TEST IMMUNOLOGY_TEST HORMONE_TEST VIRAL_TEST BACTERIAL_TEST PARASITIC_TEST FUNGAL_TEST MOLECULAR_TEST TOXICOLOGY_TEST ECHO COVID_19_TEST BLOOD_SUGAR_TEST LIPID_PROFILE HEMOGLOBIN_TEST THYROID_TEST LIVER_FUNCTION_TEST KIDNEY_FUNCTION_TEST URIC_ACID_TEST VITAMIN_D_TEST VITAMIN_B12_TEST HEMOGRAM COMPLETE_BLOOD_COUNT BLOOD_GROUPING HEPATITIS_B_TEST HEPATITIS_C_TEST HIV_TEST MALARIA_TEST DENGUE_TEST TYPHOID_TEST COVID_19_ANTIBODY_TEST COVID_19_RAPID_ANTIGEN_TEST COVID_19_RT_PCR_TEST PREGNANCY_TEST ABDOMINAL_ULTRASOUND BREAST_ULTRASOUND GYNAECOLOGICAL_ULTRASOUND MUSCULOSKELETAL_ULTRASOUND OBSTETRICAL_ULTRASOUND OCULAR_ULTRASOUND PELVIC_ULTRASOUND PROSTATE_ULTRASOUND SCROTAL_ULTRASOUND SONOHYSTEROGRAPHY THYROID_ULTRASOUND TRANSVAGINAL_ULTRASOUND ULTRASOUND_GUIDED_BIOPSY VASCULAR_ULTRASOUND BARIUM_STUDIES_SWALLOW_FOLLOW_THROUGH_MEAL_ENEMA FISTULOGRAPHY HYSTEROSALPINGOGRAPHY IVU RETROGRADE_URETHROCYSTOGRAPHY MICTURATING_VOIDING_CYSTOURETHROGRAPHY BODY_MRI BREAST_MRI CARDIAC_MRI CHEST_MRI HEAD_MRI MRI_ANGIOGRAPHY MUSCULOSKELETAL_MRI PROSTATE_MRI SPINE_MRI ABDOMINAL_CT CARDIAC_CT CHEST_CT CORONARY_CTA CRANIAL_CT CT_ANGIOGRAPHY PELVIC_CT PHARYNGEAL_CT SINUS_CT SPINE_CT"`
		ScheduleStatus     db.ScheduleStatus `json:"schedule_status" validate:"oneof=SCHEDULED CANCELED"`
		Doctor             db.Doctor         `json:"doctor" validate:"oneof=Male Female"`
		Notes              string            `json:"notes" validate:"omitempty"`
	}
	GetDiagnosticScheduleParamDTO struct {
		ScheduleID uuid.UUID `param:"schedule_id" validate:"uuid,required"`
	}
	GetDiagnosticSchedulesByCentreParamDTO struct {
		DiagnosticCentreID uuid.UUID `param:"diagnostic_centre_id" validate:"uuid,required"`
		StartDate          string    `query:"start_date" validate:"omitempty,datetime=2006-01-02"`
		EndDate            string    `query:"end_date" validate:"omitempty,datetime=2006-01-02"`
		Status             string    `query:"status" validate:"omitempty,oneof=PENDING ACCEPTED REJECTED"`
		PaginationQueryDTO
	}
	GetDiagnosticScheduleByCentreParamDTO struct {
		ScheduleID         uuid.UUID `param:"schedule_id" validate:"uuid,required"`
		DiagnosticCentreID uuid.UUID `param:"diagnostic_centre_id" validate:"uuid,required"`
	}
	UpdateDiagnosticScheduleByCentreDTO struct {
		AcceptanceStatus db.ScheduleAcceptanceStatus `json:"acceptance_status" validate:"oneof=PENDING ACCEPTED REJECTED,required"`
	}
)
