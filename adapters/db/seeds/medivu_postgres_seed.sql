--
-- PostgreSQL database dump
--

\restrict kUbgZJQXdBGtwHfVw3fcHKuQQI73y98ozVhh8IzS2IgYcdwNqumjjgqjkX2N0I7

-- Dumped from database version 15.14
-- Dumped by pg_dump version 15.14

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

--
-- Name: btree_gist; Type: EXTENSION; Schema: -; Owner: -
--

CREATE EXTENSION IF NOT EXISTS btree_gist WITH SCHEMA public;


--
-- Name: EXTENSION btree_gist; Type: COMMENT; Schema: -; Owner: 
--

COMMENT ON EXTENSION btree_gist IS 'support for indexing common datatypes in GiST';


--
-- Name: uuid-ossp; Type: EXTENSION; Schema: -; Owner: -
--

CREATE EXTENSION IF NOT EXISTS "uuid-ossp" WITH SCHEMA public;


--
-- Name: EXTENSION "uuid-ossp"; Type: COMMENT; Schema: -; Owner: 
--

COMMENT ON EXTENSION "uuid-ossp" IS 'generate universally unique identifiers (UUIDs)';


--
-- Name: appointment_status; Type: TYPE; Schema: public; Owner: abumuhsinah
--

CREATE TYPE public.appointment_status AS ENUM (
    'pending',
    'confirmed',
    'in_progress',
    'completed',
    'cancelled',
    'rescheduled'
);


ALTER TYPE public.appointment_status OWNER TO abumuhsinah;

--
-- Name: available_tests; Type: TYPE; Schema: public; Owner: abumuhsinah
--

CREATE TYPE public.available_tests AS ENUM (
    'BLOOD_TEST',
    'URINE_TEST',
    'X_RAY',
    'MRI',
    'CT_SCAN',
    'ULTRASOUND',
    'ECG',
    'EEG',
    'BIOPSY',
    'SKIN_TEST',
    'ALLERGY_TEST',
    'GENETIC_TEST',
    'IMMUNOLOGY_TEST',
    'HORMONE_TEST',
    'VIRAL_TEST',
    'BACTERIAL_TEST',
    'PARASITIC_TEST',
    'FUNGAL_TEST',
    'MOLECULAR_TEST',
    'TOXICOLOGY_TEST',
    'ECHO',
    'COVID_19_TEST',
    'OTHER',
    'BLOOD_SUGAR_TEST',
    'LIPID_PROFILE',
    'HEMOGLOBIN_TEST',
    'THYROID_TEST',
    'LIVER_FUNCTION_TEST',
    'KIDNEY_FUNCTION_TEST',
    'URIC_ACID_TEST',
    'VITAMIN_D_TEST',
    'VITAMIN_B12_TEST',
    'HEMOGRAM',
    'COMPLETE_BLOOD_COUNT',
    'BLOOD_GROUPING',
    'HEPATITIS_B_TEST',
    'HEPATITIS_C_TEST',
    'HIV_TEST',
    'MALARIA_TEST',
    'DENGUE_TEST',
    'TYPHOID_TEST',
    'COVID_19_ANTIBODY_TEST',
    'COVID_19_RAPID_ANTIGEN_TEST',
    'COVID_19_RT_PCR_TEST',
    'PREGNANCY_TEST'
);


ALTER TYPE public.available_tests OWNER TO abumuhsinah;

--
-- Name: doctor; Type: TYPE; Schema: public; Owner: abumuhsinah
--

CREATE TYPE public.doctor AS ENUM (
    'Female',
    'Male'
);


ALTER TYPE public.doctor OWNER TO abumuhsinah;

--
-- Name: document_type; Type: TYPE; Schema: public; Owner: abumuhsinah
--

CREATE TYPE public.document_type AS ENUM (
    'LAB_REPORT',
    'PRESCRIPTION',
    'DISCHARGE_SUMMARY',
    'IMAGING',
    'VACCINATION',
    'ALLERGY',
    'SURGERY',
    'CHRONIC_CONDITION',
    'FAMILY_HISTORY'
);


ALTER TYPE public.document_type OWNER TO abumuhsinah;

--
-- Name: notification_type; Type: TYPE; Schema: public; Owner: abumuhsinah
--

CREATE TYPE public.notification_type AS ENUM (
    'APPOINTMENT_CREATED',
    'APPOINTMENT_CONFIRMED',
    'APPOINTMENT_RESCHEDULED',
    'APPOINTMENT_CANCELLED',
    'APPOINTMENT_REMINDER'
);


ALTER TYPE public.notification_type OWNER TO abumuhsinah;

--
-- Name: payment_method; Type: TYPE; Schema: public; Owner: abumuhsinah
--

CREATE TYPE public.payment_method AS ENUM (
    'card',
    'transfer',
    'cash',
    'wallet'
);


ALTER TYPE public.payment_method OWNER TO abumuhsinah;

--
-- Name: payment_provider; Type: TYPE; Schema: public; Owner: abumuhsinah
--

CREATE TYPE public.payment_provider AS ENUM (
    'PAYSTACK',
    'FLUTTERWAVE',
    'STRIPE',
    'MONNIFY'
);


ALTER TYPE public.payment_provider OWNER TO abumuhsinah;

--
-- Name: payment_status; Type: TYPE; Schema: public; Owner: abumuhsinah
--

CREATE TYPE public.payment_status AS ENUM (
    'pending',
    'success',
    'failed',
    'refunded',
    'cancelled'
);


ALTER TYPE public.payment_status OWNER TO abumuhsinah;

--
-- Name: schedule_acceptance_status; Type: TYPE; Schema: public; Owner: abumuhsinah
--

CREATE TYPE public.schedule_acceptance_status AS ENUM (
    'PENDING',
    'ACCEPTED',
    'REJECTED'
);


ALTER TYPE public.schedule_acceptance_status OWNER TO abumuhsinah;

--
-- Name: schedule_status; Type: TYPE; Schema: public; Owner: abumuhsinah
--

CREATE TYPE public.schedule_status AS ENUM (
    'SCHEDULED',
    'COMPLETED',
    'CANCELED'
);


ALTER TYPE public.schedule_status OWNER TO abumuhsinah;

--
-- Name: timerange; Type: TYPE; Schema: public; Owner: abumuhsinah
--

CREATE TYPE public.timerange AS RANGE (
    subtype = time without time zone,
    multirange_type_name = public.timemultirange
);


ALTER TYPE public.timerange OWNER TO abumuhsinah;

--
-- Name: user_enum; Type: TYPE; Schema: public; Owner: abumuhsinah
--

CREATE TYPE public.user_enum AS ENUM (
    'USER',
    'DIAGNOSTIC_CENTRE_OWNERDIAGNOSTIC_CENTRE_MANAGER',
    'ADMIN',
    'DIAGNOSTIC_MANAGER',
    'DIAGNOSTIC_CENTRE_OWNER',
    'DIAGNOSTIC_CENTRE_MANAGER',
    'PATIENT'
);


ALTER TYPE public.user_enum OWNER TO abumuhsinah;

--
-- Name: weekday; Type: TYPE; Schema: public; Owner: abumuhsinah
--

CREATE TYPE public.weekday AS ENUM (
    'monday',
    'tuesday',
    'wednesday',
    'thursday',
    'friday',
    'saturday',
    'sunday'
);


ALTER TYPE public.weekday OWNER TO abumuhsinah;

--
-- Name: check_slot_availability(); Type: FUNCTION; Schema: public; Owner: abumuhsinah
--

CREATE FUNCTION public.check_slot_availability() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE
    slot_count INTEGER;
    max_slots INTEGER;
    slot_range tstzrange;
    day_name text;
BEGIN
    -- Convert the day name to lowercase and trim spaces
    day_name := TRIM(LOWER(TO_CHAR(NEW.schedule_time AT TIME ZONE 'UTC', 'day')));

    -- Get availability settings for that day
    SELECT 
        a.max_appointments,
        tstzrange(
            date_trunc('day', NEW.schedule_time AT TIME ZONE 'UTC') + a.start_time,
            date_trunc('day', NEW.schedule_time AT TIME ZONE 'UTC') + a.end_time
        ) INTO max_slots, slot_range
    FROM diagnostic_centre_availability a
    WHERE a.diagnostic_centre_id = NEW.diagnostic_centre_id
    AND a.day_of_week = day_name;

    IF max_slots IS NULL THEN
        RAISE EXCEPTION 'No availability set for this day'
            USING ERRCODE = 'check_violation';
    END IF;

    -- Check if schedule_time falls within the available time range
    IF NOT (NEW.schedule_time <@ slot_range) THEN
        RAISE EXCEPTION 'Schedule time is outside available hours'
            USING ERRCODE = 'check_violation';
    END IF;

    -- Count existing appointments in the same time slot
    SELECT COUNT(*) INTO slot_count
    FROM diagnostic_schedules s
    WHERE s.diagnostic_centre_id = NEW.diagnostic_centre_id
    AND s.schedule_time = NEW.schedule_time
    AND s.id != NEW.id;

    IF slot_count >= max_slots THEN
        RAISE EXCEPTION 'No available slots at this time'
            USING ERRCODE = 'check_violation';
    END IF;

    RETURN NEW;
END;
$$;


ALTER FUNCTION public.check_slot_availability() OWNER TO abumuhsinah;

--
-- Name: track_admin_changes(); Type: FUNCTION; Schema: public; Owner: abumuhsinah
--

CREATE FUNCTION public.track_admin_changes() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF OLD.admin_id IS NOT NULL AND NEW.admin_id IS NULL THEN
        -- Admin being unassigned
        NEW.admin_unassigned_at = NOW();
        NEW.admin_status = 'UNASSIGNED';
    ELSIF NEW.admin_id IS NOT NULL AND (OLD.admin_id IS NULL OR OLD.admin_id != NEW.admin_id) THEN
        -- New admin being assigned
        NEW.admin_assigned_at = NOW();
        NEW.admin_status = 'ASSIGNED';
    END IF;
    RETURN NEW;
END;
$$;


ALTER FUNCTION public.track_admin_changes() OWNER TO abumuhsinah;

--
-- Name: update_updated_at_column(); Type: FUNCTION; Schema: public; Owner: abumuhsinah
--

CREATE FUNCTION public.update_updated_at_column() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$;


ALTER FUNCTION public.update_updated_at_column() OWNER TO abumuhsinah;

--
-- Name: validate_appointment_time_slot(); Type: FUNCTION; Schema: public; Owner: abumuhsinah
--

CREATE FUNCTION public.validate_appointment_time_slot() RETURNS trigger
    LANGUAGE plpgsql
    AS $_$
BEGIN
    -- Make sure appointment isn't in the past
    IF NEW.appointment_date < CURRENT_TIMESTAMP THEN
        RAISE EXCEPTION 'Cannot create appointments in the past';
    END IF;

    -- Validate time slot format (HH:MM-HH:MM)
    IF NOT NEW.time_slot ~ '^([0-1][0-9]|2[0-3]):[0-5][0-9]-([0-1][0-9]|2[0-3]):[0-5][0-9]$' THEN
        RAISE EXCEPTION 'Invalid time slot format. Must be HH:MM-HH:MM';
    END IF;

    -- Check if the schedule exists and is ACCEPTED
    IF NOT EXISTS (
        SELECT 1 FROM diagnostic_schedules 
        WHERE id = NEW.schedule_id 
        AND diagnostic_centre_id = NEW.diagnostic_centre_id
        AND acceptance_status = 'ACCEPTED'
    ) THEN
        RAISE EXCEPTION 'Invalid or unconfirmed schedule';
    END IF;

    -- Check for double booking in the same time slot
    IF EXISTS (
        SELECT 1 FROM appointments
        WHERE diagnostic_centre_id = NEW.diagnostic_centre_id
        AND appointment_date = NEW.appointment_date
        AND time_slot = NEW.time_slot
        AND status NOT IN ('cancelled', 'rescheduled')
        AND id != NEW.id
    ) THEN
        RAISE EXCEPTION 'Time slot already booked';
    END IF;

    RETURN NEW;
END;
$_$;


ALTER FUNCTION public.validate_appointment_time_slot() OWNER TO abumuhsinah;

--
-- Name: validate_test_type(); Type: FUNCTION; Schema: public; Owner: abumuhsinah
--

CREATE FUNCTION public.validate_test_type() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    -- Check if the test type is available at the diagnostic center
    IF NOT EXISTS (
        SELECT 1 FROM diagnostic_centres
        WHERE id = NEW.diagnostic_centre_id
        AND NEW.test_type = ANY(available_tests)
    ) THEN
        RAISE EXCEPTION 'Test type % is not available at this diagnostic center', NEW.test_type
            USING ERRCODE = 'check_violation';
    END IF;
    RETURN NEW;
END;
$$;


ALTER FUNCTION public.validate_test_type() OWNER TO abumuhsinah;

--
-- Name: validate_uploader_id(); Type: FUNCTION; Schema: public; Owner: abumuhsinah
--

CREATE FUNCTION public.validate_uploader_id() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
  IF NEW.uploader_type = 'DIAGNOSTIC_CENTRE_MANAGER' THEN
    IF NOT EXISTS (SELECT 1 FROM diagnostic_centres WHERE id = NEW.uploader_id AND admin_id = NEW.uploader_admin_id) THEN
      RAISE EXCEPTION 'uploader_id % or uploader_admin_id % do not exist in diagnostic_centres table', NEW.uploader_id, NEW.uploader_admin_id;
    END IF;
  END IF;
  RETURN NEW;
END;
$$;


ALTER FUNCTION public.validate_uploader_id() OWNER TO abumuhsinah;

SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: appointments; Type: TABLE; Schema: public; Owner: abumuhsinah
--

CREATE TABLE public.appointments (
    id uuid DEFAULT public.uuid_generate_v4() NOT NULL,
    patient_id uuid NOT NULL,
    schedule_id uuid NOT NULL,
    diagnostic_centre_id uuid NOT NULL,
    appointment_date timestamp with time zone NOT NULL,
    time_slot character varying(20) NOT NULL,
    status public.appointment_status DEFAULT 'pending'::public.appointment_status NOT NULL,
    payment_id uuid,
    payment_status public.payment_status,
    payment_amount numeric(10,2),
    payment_date timestamp with time zone,
    check_in_time timestamp with time zone,
    completion_time timestamp with time zone,
    notes text,
    cancellation_reason text,
    cancelled_by uuid,
    cancellation_time timestamp with time zone,
    cancellation_fee numeric(10,2),
    original_appointment_id uuid,
    rescheduling_reason text,
    rescheduled_by uuid,
    rescheduling_time timestamp with time zone,
    rescheduling_fee numeric(10,2),
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    reminder_sent boolean DEFAULT false,
    reminder_sent_at timestamp with time zone,
    CONSTRAINT appointments_cancellation_fee_check CHECK ((cancellation_fee >= (0)::numeric)),
    CONSTRAINT appointments_cancellation_time_check CHECK (((cancellation_time IS NULL) OR (cancellation_time <= CURRENT_TIMESTAMP))),
    CONSTRAINT appointments_check CHECK ((((status = 'cancelled'::public.appointment_status) AND (cancellation_reason IS NOT NULL) AND (cancelled_by IS NOT NULL) AND (cancellation_time IS NOT NULL)) OR ((status <> 'cancelled'::public.appointment_status) AND (cancellation_reason IS NULL) AND (cancelled_by IS NULL) AND (cancellation_time IS NULL)))),
    CONSTRAINT appointments_check1 CHECK ((((status = 'rescheduled'::public.appointment_status) AND (rescheduling_reason IS NOT NULL) AND (rescheduled_by IS NOT NULL) AND (rescheduling_time IS NOT NULL) AND (original_appointment_id IS NOT NULL)) OR ((status <> 'rescheduled'::public.appointment_status) AND (rescheduling_reason IS NULL) AND (rescheduled_by IS NULL) AND (rescheduling_time IS NULL) AND (original_appointment_id IS NULL)))),
    CONSTRAINT appointments_check2 CHECK (((check_in_time IS NULL) OR (check_in_time >= appointment_date))),
    CONSTRAINT appointments_check3 CHECK (((completion_time IS NULL) OR (completion_time >= check_in_time))),
    CONSTRAINT appointments_check_in_time_check CHECK (((check_in_time IS NULL) OR (check_in_time <= CURRENT_TIMESTAMP))),
    CONSTRAINT appointments_completion_time_check CHECK (((completion_time IS NULL) OR (completion_time <= CURRENT_TIMESTAMP))),
    CONSTRAINT appointments_payment_amount_check CHECK ((payment_amount >= (0)::numeric)),
    CONSTRAINT appointments_payment_date_check CHECK (((payment_date IS NULL) OR (payment_date <= CURRENT_TIMESTAMP))),
    CONSTRAINT appointments_rescheduling_fee_check CHECK ((rescheduling_fee >= (0)::numeric)),
    CONSTRAINT appointments_rescheduling_time_check CHECK (((rescheduling_time IS NULL) OR (rescheduling_time <= CURRENT_TIMESTAMP)))
);


ALTER TABLE public.appointments OWNER TO abumuhsinah;

--
-- Name: diagnostic_centre_availability; Type: TABLE; Schema: public; Owner: abumuhsinah
--

CREATE TABLE public.diagnostic_centre_availability (
    id uuid DEFAULT public.uuid_generate_v4() NOT NULL,
    diagnostic_centre_id uuid NOT NULL,
    day_of_week text NOT NULL,
    start_time time without time zone NOT NULL,
    end_time time without time zone NOT NULL,
    max_appointments integer DEFAULT 0,
    slot_duration integer DEFAULT 30 NOT NULL,
    break_time integer DEFAULT 5,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP,
    updated_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT check_break_time CHECK ((break_time >= 0)),
    CONSTRAINT check_day_of_week CHECK ((day_of_week = ANY (ARRAY['monday'::text, 'tuesday'::text, 'wednesday'::text, 'thursday'::text, 'friday'::text, 'saturday'::text, 'sunday'::text]))),
    CONSTRAINT check_max_appointments CHECK ((max_appointments >= 0)),
    CONSTRAINT check_slot_duration CHECK ((slot_duration > 0)),
    CONSTRAINT check_time_range CHECK ((start_time < end_time))
);


ALTER TABLE public.diagnostic_centre_availability OWNER TO abumuhsinah;

--
-- Name: diagnostic_centre_test_prices; Type: TABLE; Schema: public; Owner: abumuhsinah
--

CREATE TABLE public.diagnostic_centre_test_prices (
    id uuid DEFAULT public.uuid_generate_v4() NOT NULL,
    diagnostic_centre_id uuid NOT NULL,
    test_type text NOT NULL,
    price numeric(10,2) NOT NULL,
    currency character varying(10) DEFAULT 'NGN'::character varying NOT NULL,
    is_active boolean DEFAULT true NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);


ALTER TABLE public.diagnostic_centre_test_prices OWNER TO abumuhsinah;

--
-- Name: diagnostic_centres; Type: TABLE; Schema: public; Owner: abumuhsinah
--

CREATE TABLE public.diagnostic_centres (
    id uuid DEFAULT public.uuid_generate_v4() NOT NULL,
    diagnostic_centre_name character varying(255) NOT NULL,
    latitude double precision,
    longitude double precision,
    address jsonb,
    contact jsonb,
    doctors text[] DEFAULT ARRAY['Male'::public.doctor] NOT NULL,
    available_tests text[] DEFAULT ARRAY['CT_SCAN'::public.available_tests] NOT NULL,
    created_by uuid NOT NULL,
    admin_id uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    admin_assigned_at timestamp with time zone,
    admin_assigned_by uuid,
    admin_unassigned_at timestamp with time zone,
    admin_unassigned_by uuid,
    admin_status character varying(20) DEFAULT 'ASSIGNED'::character varying,
    CONSTRAINT diagnostic_centres_address_check CHECK (((address IS NULL) OR (jsonb_typeof(address) = 'object'::text))),
    CONSTRAINT diagnostic_centres_admin_status_check CHECK (((admin_status)::text = ANY (ARRAY[('ASSIGNED'::character varying)::text, ('UNASSIGNED'::character varying)::text]))),
    CONSTRAINT diagnostic_centres_check CHECK ((updated_at >= created_at)),
    CONSTRAINT diagnostic_centres_contact_check CHECK (((contact IS NULL) OR (jsonb_typeof(contact) = 'object'::text))),
    CONSTRAINT diagnostic_centres_created_at_check CHECK ((created_at <= now())),
    CONSTRAINT diagnostic_centres_latitude_check CHECK (((latitude IS NULL) OR ((latitude >= ('-90'::integer)::double precision) AND (latitude <= (90)::double precision)))),
    CONSTRAINT diagnostic_centres_longitude_check CHECK (((longitude IS NULL) OR ((longitude >= ('-180'::integer)::double precision) AND (longitude <= (180)::double precision)))),
    CONSTRAINT diagnostic_centres_updated_at_check CHECK ((updated_at <= now()))
);


ALTER TABLE public.diagnostic_centres OWNER TO abumuhsinah;

--
-- Name: diagnostic_schedules; Type: TABLE; Schema: public; Owner: abumuhsinah
--

CREATE TABLE public.diagnostic_schedules (
    id uuid DEFAULT public.uuid_generate_v4() NOT NULL,
    user_id uuid NOT NULL,
    diagnostic_centre_id uuid NOT NULL,
    schedule_time timestamp with time zone NOT NULL,
    test_type text DEFAULT 'OTHER'::text NOT NULL,
    schedule_status public.schedule_status DEFAULT 'SCHEDULED'::public.schedule_status NOT NULL,
    doctor text DEFAULT 'Male'::text NOT NULL,
    acceptance_status public.schedule_acceptance_status DEFAULT 'PENDING'::public.schedule_acceptance_status NOT NULL,
    notes text,
    rejection_note text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT diagnostic_schedules_doctor_check CHECK ((doctor = ANY (ARRAY['Male'::text, 'Female'::text]))),
    CONSTRAINT diagnostic_schedules_schedule_time_check CHECK ((schedule_time >= now())),
    CONSTRAINT valid_test_type_check CHECK ((test_type = ANY (ARRAY['BLOOD_TEST'::text, 'URINE_TEST'::text, 'X_RAY'::text, 'MRI'::text, 'CT_SCAN'::text, 'ULTRASOUND'::text, 'ECG'::text, 'EEG'::text, 'BIOPSY'::text, 'SKIN_TEST'::text, 'IMMUNOLOGY_TEST'::text, 'HORMONE_TEST'::text, 'VIRAL_TEST'::text, 'BACTERIAL_TEST'::text, 'PARASITIC_TEST'::text, 'FUNGAL_TEST'::text, 'MOLECULAR_TEST'::text, 'TOXICOLOGY_TEST'::text, 'ECHO'::text, 'COVID_19_TEST'::text, 'BLOOD_SUGAR_TEST'::text, 'LIPID_PROFILE'::text, 'HEMOGLOBIN_TEST'::text, 'THYROID_TEST'::text, 'LIVER_FUNCTION_TEST'::text, 'KIDNEY_FUNCTION_TEST'::text, 'URIC_ACID_TEST'::text, 'VITAMIN_D_TEST'::text, 'VITAMIN_B12_TEST'::text, 'HEMOGRAM'::text, 'COMPLETE_BLOOD_COUNT'::text, 'BLOOD_GROUPING'::text, 'HEPATITIS_B_TEST'::text, 'HEPATITIS_C_TEST'::text, 'HIV_TEST'::text, 'MALARIA_TEST'::text, 'DENGUE_TEST'::text, 'TYPHOID_TEST'::text, 'COVID_19_ANTIBODY_TEST'::text, 'COVID_19_RAPID_ANTIGEN_TEST'::text, 'COVID_19_RT_PCR_TEST'::text, 'PREGNANCY_TEST'::text, 'ALLERGY_TEST'::text, 'GENETIC_TEST'::text, 'OTHER'::text])))
);


ALTER TABLE public.diagnostic_schedules OWNER TO abumuhsinah;

--
-- Name: email_verification_tokens; Type: TABLE; Schema: public; Owner: abumuhsinah
--

CREATE TABLE public.email_verification_tokens (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    email text NOT NULL,
    token text NOT NULL,
    used boolean DEFAULT false,
    expires_at timestamp with time zone NOT NULL,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP
);


ALTER TABLE public.email_verification_tokens OWNER TO abumuhsinah;

--
-- Name: medical_records; Type: TABLE; Schema: public; Owner: abumuhsinah
--

CREATE TABLE public.medical_records (
    id uuid DEFAULT public.uuid_generate_v4() NOT NULL,
    user_id uuid NOT NULL,
    uploader_id uuid NOT NULL,
    uploader_type public.user_enum NOT NULL,
    schedule_id uuid NOT NULL,
    title character varying(255) NOT NULL,
    document_type public.document_type NOT NULL,
    file_path text NOT NULL,
    file_type character varying(50),
    document_date date,
    uploaded_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP,
    provider_name character varying(255),
    specialty character varying(100),
    is_shared boolean DEFAULT false,
    shared_until timestamp without time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    uploader_admin_id uuid,
    CONSTRAINT medical_records_uploader_type_check CHECK ((uploader_type = ANY (ARRAY['DIAGNOSTIC_CENTRE_MANAGER'::public.user_enum, 'DIAGNOSTIC_CENTRE_OWNER'::public.user_enum])))
);


ALTER TABLE public.medical_records OWNER TO abumuhsinah;

--
-- Name: notifications; Type: TABLE; Schema: public; Owner: abumuhsinah
--

CREATE TABLE public.notifications (
    id uuid DEFAULT public.uuid_generate_v4() NOT NULL,
    user_id uuid NOT NULL,
    type public.notification_type NOT NULL,
    title character varying(255) NOT NULL,
    message text NOT NULL,
    read boolean DEFAULT false NOT NULL,
    read_at timestamp with time zone,
    metadata jsonb,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);


ALTER TABLE public.notifications OWNER TO abumuhsinah;

--
-- Name: password_reset_tokens; Type: TABLE; Schema: public; Owner: abumuhsinah
--

CREATE TABLE public.password_reset_tokens (
    id uuid NOT NULL,
    email text NOT NULL,
    token text NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    used boolean DEFAULT false,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP
);


ALTER TABLE public.password_reset_tokens OWNER TO abumuhsinah;

--
-- Name: payments; Type: TABLE; Schema: public; Owner: abumuhsinah
--

CREATE TABLE public.payments (
    id uuid DEFAULT public.uuid_generate_v4() NOT NULL,
    appointment_id uuid NOT NULL,
    patient_id uuid NOT NULL,
    diagnostic_centre_id uuid NOT NULL,
    amount numeric(10,2) NOT NULL,
    currency character varying(3) NOT NULL,
    payment_method public.payment_method NOT NULL,
    payment_status public.payment_status DEFAULT 'pending'::public.payment_status NOT NULL,
    transaction_id text,
    payment_metadata jsonb,
    payment_date timestamp with time zone,
    refund_amount numeric(10,2),
    refund_reason text,
    refund_date timestamp with time zone,
    refunded_by uuid,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    payment_provider public.payment_provider DEFAULT 'PAYSTACK'::public.payment_provider NOT NULL,
    provider_reference character varying(255),
    provider_metadata jsonb,
    CONSTRAINT payments_amount_check CHECK ((amount > (0)::numeric)),
    CONSTRAINT payments_check CHECK (((refund_amount IS NULL) OR ((refund_amount > (0)::numeric) AND (refund_amount <= amount)))),
    CONSTRAINT payments_check1 CHECK ((((payment_status = 'refunded'::public.payment_status) AND (refund_amount IS NOT NULL) AND (refund_reason IS NOT NULL) AND (refund_date IS NOT NULL) AND (refunded_by IS NOT NULL)) OR ((payment_status <> 'refunded'::public.payment_status) AND (refund_amount IS NULL) AND (refund_reason IS NULL) AND (refund_date IS NULL) AND (refunded_by IS NULL)))),
    CONSTRAINT payments_check2 CHECK ((((payment_status = 'success'::public.payment_status) AND (payment_date IS NOT NULL) AND (transaction_id IS NOT NULL)) OR ((payment_status <> 'success'::public.payment_status) AND ((payment_date IS NULL) OR (transaction_id IS NULL)))))
);


ALTER TABLE public.payments OWNER TO abumuhsinah;

--
-- Name: schema_migrations; Type: TABLE; Schema: public; Owner: abumuhsinah
--

CREATE TABLE public.schema_migrations (
    version bigint NOT NULL,
    dirty boolean NOT NULL
);


ALTER TABLE public.schema_migrations OWNER TO abumuhsinah;

--
-- Name: users; Type: TABLE; Schema: public; Owner: abumuhsinah
--

CREATE TABLE public.users (
    id uuid DEFAULT public.uuid_generate_v4() NOT NULL,
    email character varying(255),
    nin character varying(11),
    password character varying(255) NOT NULL,
    user_type public.user_enum NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    fullname character varying(255),
    email_verified boolean DEFAULT false,
    email_verified_at timestamp with time zone,
    phone_number character varying(20),
    created_admin uuid
);


ALTER TABLE public.users OWNER TO abumuhsinah;

--
-- Data for Name: appointments; Type: TABLE DATA; Schema: public; Owner: abumuhsinah
--

COPY public.appointments (id, patient_id, schedule_id, diagnostic_centre_id, appointment_date, time_slot, status, payment_id, payment_status, payment_amount, payment_date, check_in_time, completion_time, notes, cancellation_reason, cancelled_by, cancellation_time, cancellation_fee, original_appointment_id, rescheduling_reason, rescheduled_by, rescheduling_time, rescheduling_fee, created_at, updated_at, reminder_sent, reminder_sent_at) FROM stdin;
458c1897-1a6d-4823-82ab-e121ae8ea407	61f94e76-5b10-459d-ac26-808f41bb10c2	dd9402e6-a3cd-4b02-88c2-6a4d1bc3b894	23300c18-8ebb-43cf-be24-398f058a54ab	2025-07-08 12:00:00+01	11:00-11:30	confirmed	9f4dd84d-59c6-4f79-b22e-1ca95d696490	success	45000.00	\N	\N	\N	Help schedule this test, it's very urgent	\N	\N	\N	\N	\N	\N	\N	\N	\N	2025-07-04 21:36:20.246324+01	2025-07-04 21:43:30.627461+01	f	\N
2031fcf1-9b6f-489a-a5ce-5f1869afd15d	61f94e76-5b10-459d-ac26-808f41bb10c2	3074a2fc-7006-49cd-b904-2c3d06162af9	7512431d-5dad-4f37-8873-3e8ea8264e1c	2025-09-15 12:00:00+01	11:00-11:30	confirmed	44e4d095-1d50-4e5a-b14e-ea1aa157a199	success	45000.00	\N	\N	\N	Help schedule this test, it's very urgent	\N	\N	\N	\N	\N	\N	\N	\N	\N	2025-09-04 15:57:24.954987+01	2025-09-04 16:05:10.458162+01	f	\N
15d3c7fd-1fe4-48b3-bc66-6a4c4cd5dd13	61f94e76-5b10-459d-ac26-808f41bb10c2	d57ab71c-1cac-4ff7-a4ad-e465260b9d54	7512431d-5dad-4f37-8873-3e8ea8264e1c	2025-12-15 12:00:00+01	11:00-11:30	pending	f5c71ae1-7a79-4c2e-9f5c-e0877349f844	pending	45000.00	\N	\N	\N	Help schedule this test, it's very urgent	\N	\N	\N	\N	\N	\N	\N	\N	\N	2025-12-03 17:21:13.243726+01	2025-12-03 17:21:13.243726+01	f	\N
\.


--
-- Data for Name: diagnostic_centre_availability; Type: TABLE DATA; Schema: public; Owner: abumuhsinah
--

COPY public.diagnostic_centre_availability (id, diagnostic_centre_id, day_of_week, start_time, end_time, max_appointments, slot_duration, break_time, created_at, updated_at) FROM stdin;
779b95ce-ae94-4722-8eb8-1e2e15a94229	7512431d-5dad-4f37-8873-3e8ea8264e1c	monday	10:00:00	16:00:00.007	20	30	5	2025-07-03 18:50:46.3005+01	2025-07-03 18:50:46.3005+01
a0aa0274-19e3-49eb-ab5e-a01425e319cf	7512431d-5dad-4f37-8873-3e8ea8264e1c	tuesday	10:00:00	16:00:00.007	20	30	5	2025-07-03 18:50:46.3005+01	2025-07-03 18:50:46.3005+01
a092ab3e-5da6-4591-8aa2-9cb96122fe40	7512431d-5dad-4f37-8873-3e8ea8264e1c	wednesday	10:00:00	16:00:00.007	20	30	5	2025-07-03 18:50:46.3005+01	2025-07-03 18:50:46.3005+01
a6ff4c4c-7dff-442c-9ac9-3961f121ad14	7512431d-5dad-4f37-8873-3e8ea8264e1c	thursday	10:00:00	16:00:00.007	20	30	5	2025-07-03 18:50:46.3005+01	2025-07-03 18:50:46.3005+01
bcc2158e-8ae8-4ec5-ba5a-55df0cc46473	7512431d-5dad-4f37-8873-3e8ea8264e1c	friday	10:00:00	16:00:00.007	20	30	5	2025-07-03 18:50:46.3005+01	2025-07-03 18:50:46.3005+01
9fb4fea9-7570-4f01-a083-7821fd0941bb	7512431d-5dad-4f37-8873-3e8ea8264e1c	saturday	10:00:00	16:00:00.007	20	30	5	2025-07-03 18:50:46.3005+01	2025-07-03 18:50:46.3005+01
8f8f6b4a-a128-4d7a-8d9e-c745bafcc339	23300c18-8ebb-43cf-be24-398f058a54ab	monday	10:00:00	16:00:00.007	10	45	10	2025-07-03 19:48:18.097051+01	2025-07-03 19:48:18.097051+01
0cf4a80a-edc8-4bd8-83f1-78f79826cdd8	23300c18-8ebb-43cf-be24-398f058a54ab	tuesday	10:00:00	16:00:00.007	25	10	20	2025-07-03 19:48:18.097051+01	2025-07-03 19:48:18.097051+01
bac39af2-7222-4ee5-b7af-8b5b89f89229	23300c18-8ebb-43cf-be24-398f058a54ab	wednesday	10:00:00	16:00:00.007	10	30	10	2025-07-03 19:48:18.097051+01	2025-07-03 19:48:18.097051+01
4e485cd2-9d28-44a5-b888-557e5e097cd5	2566c8aa-2a15-48c2-b559-3afdf52a47c8	monday	10:00:00	16:00:00.007	10	45	10	2025-07-09 15:24:33.077204+01	2025-07-09 15:24:33.077204+01
b092b8ac-ddc4-4e9a-a8b4-5bff70201e81	2566c8aa-2a15-48c2-b559-3afdf52a47c8	tuesday	10:00:00	16:00:00.007	25	10	20	2025-07-09 15:24:33.077204+01	2025-07-09 15:24:33.077204+01
279103f7-2cf5-48a4-bf90-a05e11a96d4a	2566c8aa-2a15-48c2-b559-3afdf52a47c8	wednesday	10:00:00	16:00:00.007	10	30	10	2025-07-09 15:24:33.077204+01	2025-07-09 15:24:33.077204+01
de847a00-aed9-4bef-84a5-a352de0bca8b	fda36097-dd5f-4cef-b974-f55721ef21ab	monday	10:00:00	16:00:00.007	10	45	10	2025-12-03 15:39:39.34649+01	2025-12-03 15:39:39.34649+01
87dcc164-e21c-4f48-8fcf-4f0030f2b2cd	fda36097-dd5f-4cef-b974-f55721ef21ab	tuesday	10:00:00	16:00:00.007	25	10	20	2025-12-03 15:39:39.34649+01	2025-12-03 15:39:39.34649+01
e9cdcc78-e979-4c54-b133-095ad56a32e6	fda36097-dd5f-4cef-b974-f55721ef21ab	thursday	10:00:00	16:00:00.007	20	30	5	2025-12-03 15:39:39.34649+01	2025-12-03 15:39:39.34649+01
\.


--
-- Data for Name: diagnostic_centre_test_prices; Type: TABLE DATA; Schema: public; Owner: abumuhsinah
--

COPY public.diagnostic_centre_test_prices (id, diagnostic_centre_id, test_type, price, currency, is_active, created_at, updated_at) FROM stdin;
c65c6193-2d47-4e86-b1ec-800fee02a557	7512431d-5dad-4f37-8873-3e8ea8264e1c	CT_SCAN	25000.00	NGN	t	2025-07-02 22:41:26.336363+01	2025-07-02 22:41:26.336363+01
533e11c0-2e67-4cdb-8d37-7346d04e7a5a	7512431d-5dad-4f37-8873-3e8ea8264e1c	BLOOD_TEST	1000.00	NGN	t	2025-07-02 22:41:26.336363+01	2025-07-02 22:41:26.336363+01
d176eef8-d5a8-45a2-9714-c316edd24e6c	7512431d-5dad-4f37-8873-3e8ea8264e1c	MRI	4000.00	NGN	t	2025-07-02 22:41:26.336363+01	2025-07-02 22:41:26.336363+01
47dd8c87-7af6-4ec3-8a75-eb5c51ceaa8f	7512431d-5dad-4f37-8873-3e8ea8264e1c	ULTRASOUND	2000.00	NGN	t	2025-07-02 22:41:26.336363+01	2025-07-02 22:41:26.336363+01
3b661fdf-1991-4a52-a516-23bc6fae2d8d	23300c18-8ebb-43cf-be24-398f058a54ab	CT_SCAN	45000.00	NGN	t	2025-07-03 19:34:56.091677+01	2025-07-03 19:34:56.091677+01
e8e93729-dc67-4561-8614-205301a4c497	23300c18-8ebb-43cf-be24-398f058a54ab	BLOOD_TEST	11000.00	NGN	t	2025-07-03 19:34:56.091677+01	2025-07-03 19:34:56.091677+01
5e7278f0-3fe6-4b70-a22d-9d8f272b27fa	8829cf18-5d1d-42ce-93bd-fdffa01fe26b	CT_SCAN	45000.00	NGN	t	2025-07-09 15:12:39.656242+01	2025-07-09 15:12:39.656242+01
3ae446fd-993c-4534-9438-d3e703301185	8829cf18-5d1d-42ce-93bd-fdffa01fe26b	BLOOD_TEST	11000.00	NGN	t	2025-07-09 15:12:39.656242+01	2025-07-09 15:12:39.656242+01
2cf6356e-41f8-4480-be5e-b3bd3caa87cd	2566c8aa-2a15-48c2-b559-3afdf52a47c8	CT_SCAN	5670.00	NGN	t	2025-07-09 15:21:15.26762+01	2025-07-09 15:21:15.26762+01
092467da-2f2c-426e-854a-47f37bd4d26f	2566c8aa-2a15-48c2-b559-3afdf52a47c8	BLOOD_TEST	9087.00	NGN	t	2025-07-09 15:21:15.26762+01	2025-07-09 15:21:15.26762+01
938ca303-09fa-4a15-bcc6-85f2464e4597	f29325a4-12bb-47ba-a78b-bdf9b23db61d	CT_SCAN	5000.00	NGN	t	2025-07-09 16:52:20.775457+01	2025-07-09 16:52:20.775457+01
5ebc24d0-2995-47b1-9ca2-cab7b83e45ba	f29325a4-12bb-47ba-a78b-bdf9b23db61d	BLOOD_TEST	5000.00	NGN	t	2025-07-09 16:52:20.775457+01	2025-07-09 16:52:20.775457+01
b4a4042a-2bc7-472d-94b7-3836e3a4974e	f29325a4-12bb-47ba-a78b-bdf9b23db61d	URINE_TEST	10000.00	NGN	t	2025-07-09 16:52:20.775457+01	2025-07-09 16:52:20.775457+01
2221859e-4316-40df-a977-a80fcc0574c1	f29325a4-12bb-47ba-a78b-bdf9b23db61d	ULTRASOUND	23000.00	NGN	t	2025-07-09 16:52:20.775457+01	2025-07-09 16:52:20.775457+01
6563102a-5d9e-45df-a47a-e85af8a6818a	f29325a4-12bb-47ba-a78b-bdf9b23db61d	GENETIC_TEST	120000.00	NGN	t	2025-07-09 16:52:20.775457+01	2025-07-09 16:52:20.775457+01
dcabce4c-fbce-42c8-9dd0-3091bac8cf49	f7b1a6c0-d0db-4fc7-bd22-430596d22216	CT_SCAN	6000.00	NGN	t	2025-09-03 15:53:14.330539+01	2025-09-03 15:53:14.330539+01
62a06813-ab89-4a5b-929c-8b6dbcde9cc0	f7b1a6c0-d0db-4fc7-bd22-430596d22216	BLOOD_TEST	8000.00	NGN	t	2025-09-03 15:53:14.330539+01	2025-09-03 15:53:14.330539+01
eed0381d-0e93-499e-a6e6-7fb7a3f11225	f7b1a6c0-d0db-4fc7-bd22-430596d22216	X_RAY	52000.00	NGN	t	2025-09-03 15:53:14.330539+01	2025-09-03 15:53:14.330539+01
7b831768-dd0d-453a-93c7-ea54893c2a02	f7b1a6c0-d0db-4fc7-bd22-430596d22216	MRI	10000.00	NGN	t	2025-09-03 15:53:14.330539+01	2025-09-03 15:53:14.330539+01
bf00fda8-584c-4d8e-b2bc-b7b35e6b3c04	f7b1a6c0-d0db-4fc7-bd22-430596d22216	ULTRASOUND	23000.00	NGN	t	2025-09-03 15:53:14.330539+01	2025-09-03 15:53:14.330539+01
1c8f1a71-cd3c-4af1-859c-d17127a085da	f7b1a6c0-d0db-4fc7-bd22-430596d22216	SKIN_TEST	20500.00	NGN	t	2025-09-03 15:53:14.330539+01	2025-09-03 15:53:14.330539+01
e9417a27-b9a2-4436-a415-9c91284fbffe	f7b1a6c0-d0db-4fc7-bd22-430596d22216	URINE_TEST	18600.00	NGN	t	2025-09-03 15:53:14.330539+01	2025-09-03 15:53:14.330539+01
20543e60-4ca6-4229-ad83-3d0860711c49	f7b1a6c0-d0db-4fc7-bd22-430596d22216	BIOPSY	17600.00	NGN	t	2025-09-03 15:53:14.330539+01	2025-09-03 15:53:14.330539+01
5c637afe-daa5-416b-95d0-40f19f4725bf	f7b1a6c0-d0db-4fc7-bd22-430596d22216	GENETIC_TEST	18900.00	NGN	t	2025-09-03 15:53:14.330539+01	2025-09-03 15:53:14.330539+01
eeb7dec0-02a0-49f9-8720-5121dabd8825	f7b1a6c0-d0db-4fc7-bd22-430596d22216	IMMUNOLOGY_TEST	17900.00	NGN	t	2025-09-03 15:53:14.330539+01	2025-09-03 15:53:14.330539+01
869b8c63-b171-436e-861e-cb70cecda179	fda36097-dd5f-4cef-b974-f55721ef21ab	HORMONE_TEST	2300.50	NGN	t	2025-12-03 15:19:48.905656+01	2025-12-03 15:19:48.905656+01
2e839fb2-e3ad-4140-98da-00f93410bb36	fda36097-dd5f-4cef-b974-f55721ef21ab	PARASITIC_TEST	23000.50	NGN	t	2025-12-03 15:19:48.905656+01	2025-12-03 15:19:48.905656+01
e537c898-fcd5-48b5-a3fa-3f1115362b29	fda36097-dd5f-4cef-b974-f55721ef21ab	HEMOGLOBIN_TEST	25000.50	NGN	t	2025-12-03 15:19:48.905656+01	2025-12-03 15:19:48.905656+01
4b912842-8be2-487b-b83d-eaacba5fb0bd	06ab0c61-1668-4475-a8b8-273618a7b5c0	HORMONE_TEST	1300.50	NGN	t	2025-12-03 16:59:26.906512+01	2025-12-03 16:59:26.906512+01
f560a6b4-a993-4304-8495-103c926f3659	06ab0c61-1668-4475-a8b8-273618a7b5c0	PARASITIC_TEST	17000.50	NGN	t	2025-12-03 16:59:26.906512+01	2025-12-03 16:59:26.906512+01
dfc7306e-5437-470c-a30d-c34fee7ca172	06ab0c61-1668-4475-a8b8-273618a7b5c0	HEMOGLOBIN_TEST	24000.50	NGN	t	2025-12-03 16:59:26.906512+01	2025-12-03 16:59:26.906512+01
37f746e4-d84a-41b8-beab-57a17d975e35	06ab0c61-1668-4475-a8b8-273618a7b5c0	CT_SCAN	12000.50	NGN	t	2025-12-03 16:59:26.906512+01	2025-12-03 16:59:26.906512+01
\.


--
-- Data for Name: diagnostic_centres; Type: TABLE DATA; Schema: public; Owner: abumuhsinah
--

COPY public.diagnostic_centres (id, diagnostic_centre_name, latitude, longitude, address, contact, doctors, available_tests, created_by, admin_id, created_at, updated_at, admin_assigned_at, admin_assigned_by, admin_unassigned_at, admin_unassigned_by, admin_status) FROM stdin;
7512431d-5dad-4f37-8873-3e8ea8264e1c	Hamkad Diagnostic and Clinical Services PLC	26.5778	59.289	{"city": "Isolo", "state": "Lagos", "street": "41, Shoretire Street, Off Old Ota Road, Orile-Agege", "country": "Nigeria"}	{"email": "information@uniondiagnostic.com", "phone": ["080754517019", "08074516930"]}	{Female,Male}	{CT_SCAN,BLOOD_TEST,MRI,ULTRASOUND}	8226bc24-6a44-4fe2-9995-dae18d63624a	8b858a1b-6fa7-4e1d-bb9b-fda1f4696631	2025-07-02 22:41:26.325762+01	2025-07-02 22:41:26.325762+01	2025-07-02 22:41:26.325762+01	8226bc24-6a44-4fe2-9995-dae18d63624a	\N	\N	ASSIGNED
f7b1a6c0-d0db-4fc7-bd22-430596d22216	Neuro Diagnostic and Clinical Services PLC	31.5778	45.289	{"city": "Ile Ogbo", "state": "Abeokuta", "street": "67, Abesan Road, U-turn Bus-stop", "country": "Nigeria"}	{"email": "idi.iroko@diagnostic.com", "phone": ["080754517019", "08074516930"]}	{Female}	{CT_SCAN,BLOOD_TEST,X_RAY,MRI,ULTRASOUND,SKIN_TEST,URINE_TEST,BIOPSY,GENETIC_TEST,IMMUNOLOGY_TEST}	8226bc24-6a44-4fe2-9995-dae18d63624a	\N	2025-09-03 15:53:14.330539+01	2025-09-03 15:53:14.330539+01	\N	\N	\N	\N	ASSIGNED
23300c18-8ebb-43cf-be24-398f058a54ab	Idi-Iroko Diagnostic and Clinical Services PLC	21.5778	18.289	{"city": "Abule-Egba", "state": "Lagos", "street": "41, Jibowu Road, U-turn Bus-stop", "country": "Nigeria"}	{"email": "idi.iroko@diagnostic.com", "phone": ["080754517019", "08074516930"]}	{Female}	{CT_SCAN,BLOOD_TEST}	8226bc24-6a44-4fe2-9995-dae18d63624a	8f2e07a6-9b8b-4dbb-9722-08b4db84a5ef	2025-07-03 19:34:56.076134+01	2025-07-03 19:34:56.076134+01	2025-07-03 19:34:56.076134+01	8226bc24-6a44-4fe2-9995-dae18d63624a	\N	\N	ASSIGNED
8829cf18-5d1d-42ce-93bd-fdffa01fe26b	Iroko Diagnostic and Clinical Services PLC	56.5778	39.289	{"city": "Abule-Egba", "state": "Lagos", "street": "41, Jibowu Road, U-turn Bus-stop", "country": "Nigeria"}	{"email": "idi.iroko@diagnostic.com", "phone": ["080754517019", "08074516930"]}	{Female}	{CT_SCAN,BLOOD_TEST}	8226bc24-6a44-4fe2-9995-dae18d63624a	4e055cc6-656b-4c39-b9d4-bfca092f393a	2025-07-09 15:12:39.638117+01	2025-07-09 15:12:39.638117+01	2025-07-09 15:12:39.638117+01	8226bc24-6a44-4fe2-9995-dae18d63624a	\N	\N	ASSIGNED
2566c8aa-2a15-48c2-b559-3afdf52a47c8	Iroko Diagnostic and Clinical Services PLC	54.5778	30.289	{"city": "Abule-Egba", "state": "Lagos", "street": "41, Jibowu Road, U-turn Bus-stop", "country": "Nigeria"}	{"email": "idi.iroko@diagnostic.com", "phone": ["080754517019", "08074516930"]}	{Female}	{CT_SCAN,BLOOD_TEST}	8226bc24-6a44-4fe2-9995-dae18d63624a	e4fd1195-6aac-4a60-ba60-813c119bcf03	2025-07-09 15:21:15.259599+01	2025-07-09 15:21:15.259599+01	2025-07-09 15:21:15.259599+01	8226bc24-6a44-4fe2-9995-dae18d63624a	\N	\N	ASSIGNED
f29325a4-12bb-47ba-a78b-bdf9b23db61d	Federal Neuro Diagnostic and Clinical Services PLC	27.5778	30.289	{"city": "Abule-Egba", "state": "Lagos", "street": "41, Jibowu Road, U-turn Bus-stop", "country": "Nigeria"}	{"email": "idi.iroko@diagnostic.com", "phone": ["080754517019", "08074516930"]}	{Female,Male}	{CT_SCAN,BLOOD_TEST,URINE_TEST,ULTRASOUND,GENETIC_TEST}	8226bc24-6a44-4fe2-9995-dae18d63624a	2dfc0885-0cfb-4153-8e8f-b984a7178241	2025-07-09 16:52:20.76773+01	2025-07-09 16:52:20.76773+01	2025-07-09 16:52:20.76773+01	8226bc24-6a44-4fe2-9995-dae18d63624a	\N	\N	ASSIGNED
06ab0c61-1668-4475-a8b8-273618a7b5c0	3 Shoretire Diagnostic and Clinical Services PLC	-76.78	108.99	{"city": "Ilorin", "state": "Kwara", "street": "100", "country": "Nigeria"}	{"email": "shore@tire.com", "phone": ["+2347031187446", "+2348052325990"]}	{Male,Female}	{HORMONE_TEST,PARASITIC_TEST,HEMOGLOBIN_TEST,CT_SCAN}	8226bc24-6a44-4fe2-9995-dae18d63624a	\N	2025-12-03 16:59:26.906512+01	2025-12-03 16:59:26.906512+01	\N	\N	\N	\N	ASSIGNED
fda36097-dd5f-4cef-b974-f55721ef21ab	2 Shoretire Diagnostic and Clinical Services PLC	-65.78	97.99	{"city": "Osogbo", "state": "Osun", "street": "99", "country": "Nigeria"}	{"email": "shoretire@tire.com", "phone": ["+2347031187445", "+2348052327990"]}	{Male}	{HORMONE_TEST,PARASITIC_TEST,HEMOGLOBIN_TEST}	8226bc24-6a44-4fe2-9995-dae18d63624a	ce344c07-a407-453f-8771-1f33043fa701	2025-12-03 15:19:48.905656+01	2025-12-26 03:08:28.911115+01	2025-12-03 16:26:01.434887+01	8226bc24-6a44-4fe2-9995-dae18d63624a	\N	\N	ASSIGNED
\.


--
-- Data for Name: diagnostic_schedules; Type: TABLE DATA; Schema: public; Owner: abumuhsinah
--

COPY public.diagnostic_schedules (id, user_id, diagnostic_centre_id, schedule_time, test_type, schedule_status, doctor, acceptance_status, notes, rejection_note, created_at, updated_at) FROM stdin;
d57ab71c-1cac-4ff7-a4ad-e465260b9d54	61f94e76-5b10-459d-ac26-808f41bb10c2	7512431d-5dad-4f37-8873-3e8ea8264e1c	2025-12-15 12:00:00+01	CT_SCAN	SCHEDULED	Male	ACCEPTED	Help schedule this test, it's very urgent	\N	2025-12-03 17:21:13.243726+01	2025-12-03 17:21:13.243726+01
\.


--
-- Data for Name: email_verification_tokens; Type: TABLE DATA; Schema: public; Owner: abumuhsinah
--

COPY public.email_verification_tokens (id, email, token, used, expires_at, created_at) FROM stdin;
fc170c52-7141-4421-9293-3e60d10554cb	boluwaife.muhsinah@gmail.comm	1912e4a527a66f4e5b5639facd5881815de81742f0f675d13f16ff972cc337e6	t	2025-07-03 18:56:30.969319+01	2025-07-02 18:56:30.970437+01
704aa221-6ed3-4f0b-8081-5dfe6600140b	boluwaife.muhsinah@gmail.com	a80a00b97558bfaead04a0088336aba9589f4a060ba72a3cc1de87bf36c119d6	t	2025-07-03 18:49:54.250542+01	2025-07-02 18:49:54.298438+01
6c4ce67d-cf79-4a54-876b-f8d50ae7ab8d	qudukunle@maile.commmmmmmmmmmm	a8f06986634bd91402d8a0ba5a06a5557c83fb8868c0f3b3f3bc9bdb082e83d9	t	2025-07-07 16:44:51.900933+01	2025-07-06 16:44:51.904517+01
398fafd5-806a-469b-a17e-05313d959190	qudukunle@mail.commmmmmmmmmmm	44704d6584adc2738f6810d474d7785504dfc8433849c51ef8d63d90c948aec0	t	2025-07-07 16:44:13.498132+01	2025-07-06 16:44:13.498598+01
32846a1a-59a3-49f4-801b-65d8411c107a	quduskunle@gmail.com	6cf7919b6cd4439e869bcbe73629d716bccec668ae9f3018ec2f81779ee86cd5	t	2025-07-05 15:26:28.963918+01	2025-07-04 15:26:28.964378+01
8a754abb-4646-45c0-84a1-e03ce1ba7cac	quduskunle@gmail.comm	ba5088bfa54b9b8c816d5cd04165b747f525ba53881de75dd764c0f2912b765c	t	2025-07-06 15:04:51.716267+01	2025-07-05 15:04:51.716864+01
2f9101fa-ed7c-41a0-88b9-f1c81a6bee8e	quduskunle@gmail.commm	0510cd62b039725e2d0a950c79f41558c8fa8faf7b2abeec070008c7348cf567	f	2025-07-06 18:13:35.397705+01	2025-07-05 18:13:35.398215+01
81403a0d-620d-41cd-9f81-7be99628dea4	quduskunle@gmai.comm	dcc67649f66a15e9e5c9513399c50e62534852c463e7fe4c4a4e22fcad9cadf2	f	2025-07-06 18:23:38.692814+01	2025-07-05 18:23:38.693541+01
56a068a4-8e02-4c79-bc99-dce9a8540639	quduskunle@gmai.com	e168b339412095aca6fab141c78932ff0100c5f4f6ddd42418266e048086a996	f	2025-07-06 18:24:40.793699+01	2025-07-05 18:24:40.794224+01
dd416fa6-4748-4405-b2bc-7e88748b0657	quduskunle@gmai.co	38875d3faca1381fdf99e5817ca725324cd3cc9b491d1b4855b0acb853392203	f	2025-07-06 18:29:09.950739+01	2025-07-05 18:29:09.951418+01
b41da64a-8016-4250-8052-2bc48db39c16	quduskunle@gmai.commm	b74c262bf0b0ee968c2945f5baa175c11ddfd91ed109145ac351694b92702811	f	2025-07-06 18:30:30.488291+01	2025-07-05 18:30:30.491965+01
dce6a5c3-463f-49a7-b0cd-8b7037b16fc8	quduskunle@gmai.commmm	987b80514faa7610eeab7f6f0ce554498e5e809cd77d05d868e52b47db535e9f	f	2025-07-06 18:32:06.121059+01	2025-07-05 18:32:06.123108+01
d9491fb3-e7b5-4a4e-94e4-d29826eba2bd	quduskunle@gmai.commmmm	433662aa12f13119c3cbe5904fc117773a68a3a6ef4cf90908e6b41822f27ad6	f	2025-07-06 18:32:45.821391+01	2025-07-05 18:32:45.821491+01
21da5646-abaf-4466-a37f-945f1b465da1	quduskunle@gmai.commmmmm	a22b227178855dbcf369cefbbf6589282412b35990e3b697c31c2c9a90aba773	f	2025-07-06 18:36:50.120766+01	2025-07-05 18:36:50.121251+01
0fe1aea2-8ce6-4584-ae3b-4bba596ea26e	quduskunl@gmai.commmmmm	010a3286e819d90499baf90e082ec30eef4c9cdbc98193280c22956cf5f696ff	f	2025-07-06 18:37:58.919998+01	2025-07-05 18:37:58.920462+01
223f41ed-c9ff-4c6b-b01c-67d789ab69e5	quduskunl@gmai.commmmm	74394ffa94cf3fd46181f2c3c610beda4b3ebda083539f5e1a2fbf1612c50d49	f	2025-07-06 18:38:54.455431+01	2025-07-05 18:38:54.455947+01
46901d12-cdb7-4f16-a64a-ff77d7e3691e	quduskunle@mail.comm	ffaf116a2b9da9185749ab7651e8513b20042d3d745ed03fe25517a7dd829615	f	2025-07-06 20:13:11.179035+01	2025-07-05 20:13:11.179436+01
53bd5786-5ac1-4e8c-a987-2179e3af40e3	quduskunle@mail.commm	d418a712033a3956ec0f79848b5347c595328e8c3be2e56474f92b0e36ec7aa7	f	2025-07-06 20:51:37.278257+01	2025-07-05 20:51:37.279116+01
23074d1b-ac2d-4708-bdfa-3fa60ea18c60	quduskunle@mail.commmm	e04a2dcd330b9c4644fa1599d9695574a3f0e10c9dbe20a9a2a5405de051145e	f	2025-07-06 20:55:41.776713+01	2025-07-05 20:55:41.777128+01
b7bb6df3-64c3-4f23-bcaa-fedae563e250	qudukunle@mail.commmm	8bb6fd2827aebd6bd4243f4f664c5eec8deda93a4d61885bc284cd303a297b77	f	2025-07-06 21:21:25.787312+01	2025-07-05 21:21:25.787727+01
b2993bd9-0d31-4bd1-8b61-792fb2ff42e0	qudukunle@mail.commmmm	6b2403b54b93ba430027afad790ba85976fff6d9ea09e4527e9f699d56a61ae9	t	2025-07-06 21:25:24.327631+01	2025-07-05 21:25:24.328102+01
f0b229d2-239e-477c-bf59-7fbe7361e142	qudukunle@mail.commmmmmm	c29e6426746749a9bb75d28a2c8287a597e0fa23127e89ff31798cba1836a9c1	f	2025-07-06 21:30:05.110096+01	2025-07-05 21:30:05.110251+01
de5a76f7-a20a-4d74-b696-3a9dfca6317a	qudukunle@mail.commmmmm	13da2776d9a89a3139cb0760eca132bd4414519bf6897c609125662e70402882	t	2025-07-06 21:29:24.37709+01	2025-07-05 21:29:24.378048+01
f44f12c9-80fc-4863-a84c-fa6a7cd812ad	qudukunle@mail.commmmmmmm	80b690a67cd20ea51f6f79ee1cd40796be258cf096f75639fd999ca1729b29b4	f	2025-07-06 21:32:36.475651+01	2025-07-05 21:32:36.477712+01
24cd5559-ee50-4bc2-9f47-778b7cdc5d8b	qudukunl@mail.commmmmmmm	79b78ed4a49c6682ba8ea48ea723802c69389057fb93b9acd029b820130cca42	t	2025-07-06 21:37:51.496536+01	2025-07-05 21:37:51.498081+01
c86c0787-6cc3-4633-892b-84cacfb87f37	qudukunl@mail.commmmmmmmm	fe0c110be348fe3af81c8f472879f2029424b43cf637d31f4fd978329cfc1470	f	2025-07-07 16:39:10.761097+01	2025-07-06 16:39:10.76212+01
f13c54af-6fc5-4271-b5d8-b3b91d035f70	qudukunl@mail.commmmmmmmmm	55272591c9be5c26bedb22905140bcfcde0b4f7880a08593cb9648373d7c6422	t	2025-07-07 16:39:19.962167+01	2025-07-06 16:39:19.962248+01
5cab8efc-5554-4a6b-9ca7-4da6a903c29e	qudukunle@maile.commmmmmmmmm	9832773bb03026dbae318c8813693281c3245f026bd5c884b4f2f1490da8240b	t	2025-07-07 16:45:08.473375+01	2025-07-06 16:45:08.473555+01
054bff84-871c-43c1-abd6-8ebc9f590290	qudukunle@maile.commmmmmmmmmm	e8b8608b775c35f06c1db74b07907c213855eca18ead281ad981a6255e8aa366	t	2025-07-07 16:44:59.934844+01	2025-07-06 16:44:59.934992+01
f0e30683-a192-40da-a800-0cdf3ae1f4db	qudukunle@mail.commmmmmmmmmm	e95c340dffe4c09b3bebf7cef4b1634eeedc1305d41014b68245e00858d416a0	t	2025-07-07 16:44:01.261515+01	2025-07-06 16:44:01.262528+01
7d75320e-3271-469d-be9a-9a76fd365cd2	qudukunle@mail.commmmmmmmmm	ddf38af2efdd2bd11ea5967655f86da9b0bbacedc59f9e98181c4041c15bbaad	t	2025-07-07 16:42:20.03583+01	2025-07-06 16:42:20.038065+01
92087071-367b-4909-90bc-831f73c1b0d2	quduskunle@mail.com	78ed73d97189dfddb7a35911cd272d93ef46305f0b79d2328ddb7c3fdd9b6c9b	t	2025-07-06 20:04:43.104926+01	2025-07-05 20:04:43.105433+01
ce9b6160-902e-4f33-888e-3cab605faca3	quduskun@gmai.commmmmm	17dc331ebbe14263846516220aa394caa27111165250a14a91e036973542a290	t	2025-07-06 19:42:37.498332+01	2025-07-05 19:42:37.498841+01
340fa2e9-d44c-4ff1-8230-7cb408a039c7	qudukunle@maile.commmmmmmmm	cbe76aa730c1db8c9c98c0e6b4c6efcc2a8dd05e0c59b3230e9b78fae090be2d	f	2025-07-07 16:55:30.108402+01	2025-07-06 16:55:30.109198+01
a5a41cf3-0651-4dd2-9fa4-b9676587711f	qudukunle@maile.commmmmmmm	3d518262deb66048c967ceb4810b41451732e0952de42c4a81001c3c8defcd47	f	2025-07-07 16:55:46.220779+01	2025-07-06 16:55:46.220874+01
3249e68d-1804-4967-b274-f218e66a3330	qudukunle@maile.commmmmmm	ee9aec8d048b2cca1946146685321720ceeafb1a5d6163a07e9e7acef69341f0	f	2025-07-07 16:56:57.254431+01	2025-07-06 16:56:57.254937+01
f5085a2c-10ec-4900-b509-c5f51ff0389d	qudukunle@maile.commmmmm	c1fbd9fcb046f8086c7320117b9c86ab323e41be7f649f4081e8f0abb1338e12	f	2025-07-07 16:57:49.375852+01	2025-07-06 16:57:49.376526+01
dce201fa-a0aa-44ec-86c3-cf2f89237a51	qudukunle@maile.commmmm	47665a339c6b421a4377c9af67b3d10c0c8eb6ddf216f4ebc1e1bfbb0bb0f13e	f	2025-07-07 16:58:02.456064+01	2025-07-06 16:58:02.456149+01
53e0cc62-632e-487f-9e81-e3550b818283	qudukunle@maile.commmm	44136ae8235f2d1838adb7605329a12edac54b084575c8e30fcb69171cb39992	f	2025-07-07 16:59:15.891872+01	2025-07-06 16:59:15.89863+01
e639939a-08ba-4f9c-b730-8b248e94584f	qudukunle@maile.commm	b901117e3e9fcfc5311178bed8e7ba192321a72c1b1c62e6a761849023c9300a	f	2025-07-07 17:05:06.804166+01	2025-07-06 17:05:06.804539+01
b4d3f070-bf41-4651-a0d6-cf6d36143f5f	qudukunle@m.commm	140bffc444ef377f4392c792db7c68e1f7508866e09866cdb9bcda451b8170e8	f	2025-07-09 17:54:34.970945+01	2025-07-08 17:54:34.973189+01
fb387c53-fc06-477e-8e76-7b43c8caa371	qudukunle@mail.commm	b5a321605a8b50d34cabbb85ca76b650187dabba922e808a6e682fcb5abe6bbd	f	2025-07-09 17:58:33.703384+01	2025-07-08 17:58:33.703795+01
da0fa739-3275-48a2-a33a-6c5841f47b72	qudukunle@yail.com	2af0d95145875ff18297be3720a7de43ee70784b1d0ecb61bf369d4447396668	f	2025-07-09 18:13:36.167563+01	2025-07-08 18:13:36.16933+01
c208305d-3d03-4071-8a4a-e406304b518c	qudus@yail.com	aba4cfd8f6d3fb340ac89a50d34ab82cf4fe25e7bb75e17148ba9c1aaa3de48e	f	2025-07-09 19:45:25.039595+01	2025-07-08 19:45:25.040197+01
4328afb2-b2b1-409b-92a0-b4a5a34b6415	quduskunlee@yail.com	82f49672f4a2b27d7137c381e8da7a5802b0f956ffcbe1ed5f197c35c25d1f0f	t	2025-07-09 19:49:23.74496+01	2025-07-08 19:49:23.745352+01
3cc4ca85-8d5b-47c5-8875-0179b1ce34bc	quduskunleee@yail.com	746e2afd5ed37a807925c85dbe95f80002534be8297b7af4d95609d97b265ba7	f	2025-07-09 19:58:06.935413+01	2025-07-08 19:58:06.936011+01
96338414-d3cc-448b-8a11-50671ab70639	quduskunleeee@yail.com	9b19d7e25ae4fc4c4f8e851f8dba22556f1ccdc30a9fdc76225a6d93e735590c	f	2025-07-09 20:05:22.005344+01	2025-07-08 20:05:22.005864+01
0401ccf8-0513-44ac-8cf4-1c6dd576457f	quduskunleeeee@yail.com	6e583ec95a6310cdb0d305cf25150606bc7293e70426f6d5be7a31ecf2b4d920	t	2025-07-09 20:06:07.934013+01	2025-07-08 20:06:07.934383+01
25527b6c-54cf-4ef9-a97c-06c92e043359	quduskunleeeee@yail.comm	dcf16e2c699602cecde54ba8133d4ed04e3913cc17e926f34785f767af99f3a2	t	2025-07-09 21:06:50.88864+01	2025-07-08 21:06:50.88913+01
f68dd4ae-3978-484b-9970-67f50feafcbb	quduskunleeeeee@yail.comm	d5371595f22e4531eedeb5babbcab7bdd120ff77165f6e7790af60402f9a446f	f	2025-07-09 21:20:00.568063+01	2025-07-08 21:20:00.56845+01
c888e52e-f7ce-4117-a76d-2ac6febd9eb4	quduskunleeeeeee@yail.comm	a6028dffe47f6d6666c75cf9f125f1405d4910dfca423b5d3dc3a04c2cf814fc	f	2025-07-09 21:20:08.280772+01	2025-07-08 21:20:08.28243+01
3c39b1bb-9c27-45a0-87cd-002752beddd3	quduskunleeeeeee@yaill.comm	2e26155a2a9de7b06a50daf750715c9b6efa0e789a32dcc829d1145bb9a979e2	f	2025-07-09 21:20:50.975815+01	2025-07-08 21:20:50.975999+01
dde340a3-d0d5-4300-9560-df052e39665e	qudusk@yaill.comm	b54699895732d9708810ac83623caf8a2e66b82323524e1c0ec4090d66cb32a4	f	2025-07-18 15:35:06.616029+01	2025-07-17 15:35:06.616943+01
1d1e60a0-fa3e-43fe-ae99-2f2f8d001fbc	abdul-quddus.yekeen@diagnoxix.com	75511876a6857fc3cd40d6138064a595e99d4d5ff7f7bb6149f8db4f0710f954	t	2025-07-18 17:15:43.537044+01	2025-07-17 17:15:43.537526+01
64d7b8ee-8de9-4167-8261-70f45ecc16ea	example@diagnoxix.com	5eafe04c95a48eaa2b170e3b2a5d41016b4357012c48d1cde21a76c0b0fc0d34	f	2025-08-28 11:11:04.638461+01	2025-08-27 11:11:04.639941+01
be2bc75e-eb40-4cff-8a07-a9549eda6342	assets@diagnoxix.com	368f512f7aa81564dc2338c9def8e67c9928cabbc9f8879ee88e60e19fe1d311	f	2025-12-04 15:02:10.11835+01	2025-12-03 15:02:10.121288+01
024e44c5-0a27-440a-bdac-a7a9660202f4	quduskunle@gmail.com	a93e5114e3ab8b79a78e159e91f0e69bf5ed3a5914b03fa834ce8f63350002c5	f	2025-12-25 17:37:14.973974+01	2025-12-24 17:37:15.153977+01
\.


--
-- Data for Name: medical_records; Type: TABLE DATA; Schema: public; Owner: abumuhsinah
--

COPY public.medical_records (id, user_id, uploader_id, uploader_type, schedule_id, title, document_type, file_path, file_type, document_date, uploaded_at, provider_name, specialty, is_shared, shared_until, created_at, updated_at, uploader_admin_id) FROM stdin;
b8e3c388-6aad-4d91-abbd-0911efa5491b	61f94e76-5b10-459d-ac26-808f41bb10c2	23300c18-8ebb-43cf-be24-398f058a54ab	DIAGNOSTIC_CENTRE_MANAGER	dd9402e6-a3cd-4b02-88c2-6a4d1bc3b894	Example Medical Record Title	LAB_REPORT	uplaoding		\N	2025-08-15 17:29:58.199534	Example Hospital	Cardiology	t	2025-07-01 00:00:00	2025-08-15 17:29:58.20016+01	2025-08-15 17:29:58.20016+01	8f2e07a6-9b8b-4dbb-9722-08b4db84a5ef
4ba2282d-fba3-4dea-bb85-39c9d41a0478	61f94e76-5b10-459d-ac26-808f41bb10c2	23300c18-8ebb-43cf-be24-398f058a54ab	DIAGNOSTIC_CENTRE_MANAGER	dd9402e6-a3cd-4b02-88c2-6a4d1bc3b894	Example Medical Record Title	LAB_REPORT	uplaoding		\N	2025-08-15 17:31:32.535769	Example Hospital	Cardiology	t	2025-07-01 00:00:00	2025-08-15 17:31:32.538158+01	2025-08-15 17:31:32.538158+01	8f2e07a6-9b8b-4dbb-9722-08b4db84a5ef
146ab1ae-e6f9-4def-8851-7c577c307998	61f94e76-5b10-459d-ac26-808f41bb10c2	23300c18-8ebb-43cf-be24-398f058a54ab	DIAGNOSTIC_CENTRE_MANAGER	dd9402e6-a3cd-4b02-88c2-6a4d1bc3b894	Example Medical Record Title	LAB_REPORT	uplaoding		\N	2025-08-15 17:33:03.27111	Example Hospital	Cardiology	t	2025-07-01 00:00:00	2025-08-15 17:33:03.272352+01	2025-08-15 17:33:03.272352+01	8f2e07a6-9b8b-4dbb-9722-08b4db84a5ef
0ce6120e-42cf-41d6-b1af-489ee677cc25	61f94e76-5b10-459d-ac26-808f41bb10c2	23300c18-8ebb-43cf-be24-398f058a54ab	DIAGNOSTIC_CENTRE_MANAGER	dd9402e6-a3cd-4b02-88c2-6a4d1bc3b894	Example Medical Record Title	LAB_REPORT	uplaoding		\N	2025-08-15 17:33:30.119356	Example Hospital	Cardiology	t	2025-07-01 00:00:00	2025-08-15 17:33:30.12026+01	2025-08-15 17:33:30.12026+01	8f2e07a6-9b8b-4dbb-9722-08b4db84a5ef
04c699c8-c2d0-4f94-a2dc-6a621cb7687c	61f94e76-5b10-459d-ac26-808f41bb10c2	23300c18-8ebb-43cf-be24-398f058a54ab	DIAGNOSTIC_CENTRE_MANAGER	dd9402e6-a3cd-4b02-88c2-6a4d1bc3b894	Example Medical Record Title	LAB_REPORT	uplaoding		\N	2025-08-15 17:39:20.222008	Example Hospital	Cardiology	t	2025-07-01 00:00:00	2025-08-15 17:39:20.222591+01	2025-08-15 17:39:20.222591+01	8f2e07a6-9b8b-4dbb-9722-08b4db84a5ef
e67059f6-eea8-49f0-a1a1-32d759ad27ce	61f94e76-5b10-459d-ac26-808f41bb10c2	23300c18-8ebb-43cf-be24-398f058a54ab	DIAGNOSTIC_CENTRE_MANAGER	dd9402e6-a3cd-4b02-88c2-6a4d1bc3b894	Example Medical Record Title	LAB_REPORT	uplaoding		\N	2025-08-15 17:40:34.325007	Example Hospital	Cardiology	t	2025-07-01 00:00:00	2025-08-15 17:40:34.326851+01	2025-08-15 17:40:34.326851+01	8f2e07a6-9b8b-4dbb-9722-08b4db84a5ef
ba323c98-3a49-402c-8c40-ad1a8f793987	61f94e76-5b10-459d-ac26-808f41bb10c2	23300c18-8ebb-43cf-be24-398f058a54ab	DIAGNOSTIC_CENTRE_MANAGER	dd9402e6-a3cd-4b02-88c2-6a4d1bc3b894	Example Medical Record Title	LAB_REPORT	https://res.cloudinary.com/halalmeat/image/upload/v1755276097/medivue/nyh7ywym29ax5aogobcu.png		\N	2025-08-15 17:41:35.181681	Example Hospital	Cardiology	t	2025-07-01 00:00:00	2025-08-15 17:41:35.185441+01	2025-08-15 17:41:38.508212+01	8f2e07a6-9b8b-4dbb-9722-08b4db84a5ef
b7356901-d0d9-426a-baf7-a84f4b43cdc7	61f94e76-5b10-459d-ac26-808f41bb10c2	23300c18-8ebb-43cf-be24-398f058a54ab	DIAGNOSTIC_CENTRE_MANAGER	dd9402e6-a3cd-4b02-88c2-6a4d1bc3b894	Example Medical Record Title	LAB_REPORT	https://res.cloudinary.com/halalmeat/image/upload/v1755276157/medivue/jl1ev2pnqlb5mvw1ucni.png		\N	2025-08-15 17:42:33.934007	Example Hospital	Cardiology	t	2025-07-01 00:00:00	2025-08-15 17:42:33.934768+01	2025-08-15 17:42:37.599197+01	8f2e07a6-9b8b-4dbb-9722-08b4db84a5ef
7fdc1d56-aecf-4985-90fb-cc082a6d7d54	61f94e76-5b10-459d-ac26-808f41bb10c2	23300c18-8ebb-43cf-be24-398f058a54ab	DIAGNOSTIC_CENTRE_MANAGER	dd9402e6-a3cd-4b02-88c2-6a4d1bc3b894	Example Medical Record Title	LAB_REPORT	https://res.cloudinary.com/halalmeat/image/upload/v1755356238/medivue/l0vb7axzmwrw2nkaoogd.png		\N	2025-08-16 15:57:12.654808	Example Hospital	Cardiology	t	2025-07-01 00:00:00	2025-08-16 15:57:12.657832+01	2025-08-16 15:57:18.724365+01	8f2e07a6-9b8b-4dbb-9722-08b4db84a5ef
6b62499e-a4e2-408e-bce2-e282f7ccda46	61f94e76-5b10-459d-ac26-808f41bb10c2	23300c18-8ebb-43cf-be24-398f058a54ab	DIAGNOSTIC_CENTRE_MANAGER	dd9402e6-a3cd-4b02-88c2-6a4d1bc3b894	Example Medical Record Title	LAB_REPORT	https://res.cloudinary.com/halalmeat/image/upload/v1755356425/medivue/xpvwwk0lp53yo6u8wjds.png		\N	2025-08-16 16:00:21.093382	Example Hospital	Cardiology	t	2025-07-01 00:00:00	2025-08-16 16:00:21.093956+01	2025-08-16 16:00:25.625778+01	8f2e07a6-9b8b-4dbb-9722-08b4db84a5ef
12662e35-e236-4b1d-9153-1134a0ec1b90	61f94e76-5b10-459d-ac26-808f41bb10c2	23300c18-8ebb-43cf-be24-398f058a54ab	DIAGNOSTIC_CENTRE_MANAGER	dd9402e6-a3cd-4b02-88c2-6a4d1bc3b894	Example Medical Record Title	LAB_REPORT	https://res.cloudinary.com/halalmeat/image/upload/v1755358691/medivue/sa504mzubeopvxtamw3i.png		\N	2025-08-16 16:38:07.650506	Example Hospital	Cardiology	t	2025-07-01 00:00:00	2025-08-16 16:38:07.651458+01	2025-08-16 16:38:11.348904+01	8f2e07a6-9b8b-4dbb-9722-08b4db84a5ef
30e9a906-a7cc-4efc-8db7-eb112816ce27	61f94e76-5b10-459d-ac26-808f41bb10c2	23300c18-8ebb-43cf-be24-398f058a54ab	DIAGNOSTIC_CENTRE_MANAGER	dd9402e6-a3cd-4b02-88c2-6a4d1bc3b894	Example Medical Record Title	LAB_REPORT	https://res.cloudinary.com/halalmeat/image/upload/v1755358739/medivue/cbt42nal1i1mx6s99pew.pdf		\N	2025-08-16 16:38:57.356251	Example Hospital	Cardiology	t	2025-07-01 00:00:00	2025-08-16 16:38:57.356684+01	2025-08-16 16:38:59.792271+01	8f2e07a6-9b8b-4dbb-9722-08b4db84a5ef
ab4af8c7-24c2-4ee1-a53b-58f26281c1f4	61f94e76-5b10-459d-ac26-808f41bb10c2	23300c18-8ebb-43cf-be24-398f058a54ab	DIAGNOSTIC_CENTRE_MANAGER	dd9402e6-a3cd-4b02-88c2-6a4d1bc3b894	Example Medical Record Title	LAB_REPORT	https://res.cloudinary.com/halalmeat/image/upload/v1755358833/medivue/uozo9s2if6tpvr1saovj.png		\N	2025-08-16 16:40:29.556549	Example Hospital	Cardiology	t	2025-07-01 00:00:00	2025-08-16 16:40:29.557372+01	2025-08-16 16:40:34.73499+01	8f2e07a6-9b8b-4dbb-9722-08b4db84a5ef
262a2952-ed13-4c80-9c66-2b064e886473	61f94e76-5b10-459d-ac26-808f41bb10c2	23300c18-8ebb-43cf-be24-398f058a54ab	DIAGNOSTIC_CENTRE_MANAGER	dd9402e6-a3cd-4b02-88c2-6a4d1bc3b894	Example Medical Record Title	LAB_REPORT	https://res.cloudinary.com/halalmeat/image/upload/v1755359071/medivue/vzxgap9lcpeenza7umyp.png		\N	2025-08-16 16:44:28.077346	Example Hospital	Cardiology	t	2025-07-01 00:00:00	2025-08-16 16:44:28.07796+01	2025-08-16 16:44:33.430351+01	8f2e07a6-9b8b-4dbb-9722-08b4db84a5ef
6d7f1d65-ee2c-4701-8cdd-5612a2219581	61f94e76-5b10-459d-ac26-808f41bb10c2	23300c18-8ebb-43cf-be24-398f058a54ab	DIAGNOSTIC_CENTRE_MANAGER	dd9402e6-a3cd-4b02-88c2-6a4d1bc3b894	Example Medical Record Title	LAB_REPORT	https://res.cloudinary.com/halalmeat/image/upload/v1755359399/medivue/dkerq9i9xy13xs0p5qmn.png		\N	2025-08-16 16:49:51.072487	Example Hospital	Cardiology	t	2025-07-01 00:00:00	2025-08-16 16:49:51.074455+01	2025-08-16 16:50:00.906201+01	8f2e07a6-9b8b-4dbb-9722-08b4db84a5ef
7a5c5560-883c-4ab8-9b4f-61e1ba5eab4a	61f94e76-5b10-459d-ac26-808f41bb10c2	23300c18-8ebb-43cf-be24-398f058a54ab	DIAGNOSTIC_CENTRE_MANAGER	dd9402e6-a3cd-4b02-88c2-6a4d1bc3b894	Example Medical Record Title	LAB_REPORT	https://res.cloudinary.com/halalmeat/image/upload/v1755360331/medivue/hh3y5r4uehqreccyqa1c.png		\N	2025-08-16 17:05:26.975525	Example Hospital	Cardiology	t	2025-07-01 00:00:00	2025-08-16 17:05:26.97704+01	2025-08-16 17:05:32.680098+01	8f2e07a6-9b8b-4dbb-9722-08b4db84a5ef
d762b822-8d41-4f0b-8578-0adef83bdce0	61f94e76-5b10-459d-ac26-808f41bb10c2	23300c18-8ebb-43cf-be24-398f058a54ab	DIAGNOSTIC_CENTRE_MANAGER	dd9402e6-a3cd-4b02-88c2-6a4d1bc3b894	Example Medical Record Title	LAB_REPORT	https://res.cloudinary.com/halalmeat/image/upload/v1755360366/medivue/bxzswkptowxwjpkozatp.png		\N	2025-08-16 17:06:04.801985	Example Hospital	Cardiology	t	2025-07-01 00:00:00	2025-08-16 17:06:04.802162+01	2025-08-16 17:06:06.602579+01	8f2e07a6-9b8b-4dbb-9722-08b4db84a5ef
dea5a722-943d-4158-96b7-b2c909a80783	61f94e76-5b10-459d-ac26-808f41bb10c2	23300c18-8ebb-43cf-be24-398f058a54ab	DIAGNOSTIC_CENTRE_MANAGER	dd9402e6-a3cd-4b02-88c2-6a4d1bc3b894	Example Medical Record Title	LAB_REPORT	https://res.cloudinary.com/halalmeat/image/upload/v1755360397/medivue/lkruvjlncc3i1frl7mbz.jpg		\N	2025-08-16 17:06:36.286992	Example Hospital	Cardiology	t	2025-07-01 00:00:00	2025-08-16 17:06:36.287717+01	2025-08-16 17:06:37.723945+01	8f2e07a6-9b8b-4dbb-9722-08b4db84a5ef
13dd2051-787a-4684-8a7e-05c96f14e797	61f94e76-5b10-459d-ac26-808f41bb10c2	23300c18-8ebb-43cf-be24-398f058a54ab	DIAGNOSTIC_CENTRE_MANAGER	dd9402e6-a3cd-4b02-88c2-6a4d1bc3b894	Example Medical Record Title	LAB_REPORT	https://res.cloudinary.com/halalmeat/image/upload/v1755362205/medivue/sbuvzwlqs7hpuyn61fqs.jpg		\N	2025-08-16 17:36:41.696691	Example Hospital	Cardiology	t	2025-07-01 00:00:00	2025-08-16 17:36:41.698638+01	2025-08-16 17:36:46.466987+01	8f2e07a6-9b8b-4dbb-9722-08b4db84a5ef
18936ddf-07b9-4f50-b0de-eb327c72e40d	61f94e76-5b10-459d-ac26-808f41bb10c2	23300c18-8ebb-43cf-be24-398f058a54ab	DIAGNOSTIC_CENTRE_MANAGER	dd9402e6-a3cd-4b02-88c2-6a4d1bc3b894	Example Medical Record Title	LAB_REPORT	https://res.cloudinary.com/halalmeat/image/upload/v1755362210/medivue/fqywtkzskwvefmzlt1ta.jpg		\N	2025-08-16 17:36:50.107817	Example Hospital	Cardiology	t	2025-07-01 00:00:00	2025-08-16 17:36:50.107997+01	2025-08-16 17:36:51.929655+01	8f2e07a6-9b8b-4dbb-9722-08b4db84a5ef
1820947c-adf9-4a57-b496-b45c3c7ced43	61f94e76-5b10-459d-ac26-808f41bb10c2	23300c18-8ebb-43cf-be24-398f058a54ab	DIAGNOSTIC_CENTRE_MANAGER	dd9402e6-a3cd-4b02-88c2-6a4d1bc3b894	Example Medical Record Title	LAB_REPORT	https://res.cloudinary.com/halalmeat/image/upload/v1755362463/medivue/pelhw9ld12i0oro9elp9.jpg		\N	2025-08-16 17:41:00.832935	Example Hospital	Cardiology	t	2025-07-01 00:00:00	2025-08-16 17:41:00.836818+01	2025-08-16 17:41:04.444571+01	8f2e07a6-9b8b-4dbb-9722-08b4db84a5ef
4138fd0b-eb13-4ff9-8dbb-f41b8dcf5dc7	61f94e76-5b10-459d-ac26-808f41bb10c2	23300c18-8ebb-43cf-be24-398f058a54ab	DIAGNOSTIC_CENTRE_MANAGER	dd9402e6-a3cd-4b02-88c2-6a4d1bc3b894	Example Medical Record Title	LAB_REPORT	https://res.cloudinary.com/halalmeat/image/upload/v1755362552/medivue/nnmcxet71zbksjlpeivh.jpg		\N	2025-08-16 17:42:29.080943	Example Hospital	Cardiology	t	2025-07-01 00:00:00	2025-08-16 17:42:29.081893+01	2025-08-16 17:42:33.029543+01	8f2e07a6-9b8b-4dbb-9722-08b4db84a5ef
417382db-3383-4611-8e3e-d38eee91c37b	61f94e76-5b10-459d-ac26-808f41bb10c2	23300c18-8ebb-43cf-be24-398f058a54ab	DIAGNOSTIC_CENTRE_MANAGER	dd9402e6-a3cd-4b02-88c2-6a4d1bc3b894	Example Medical Record Title	LAB_REPORT	https://res.cloudinary.com/halalmeat/image/upload/v1755362640/medivue/jerwb1k9miornlyvmos4.jpg		\N	2025-08-16 17:43:58.789324	Example Hospital	Cardiology	t	2025-07-01 00:00:00	2025-08-16 17:43:58.790602+01	2025-08-16 17:44:01.105403+01	8f2e07a6-9b8b-4dbb-9722-08b4db84a5ef
\.


--
-- Data for Name: notifications; Type: TABLE DATA; Schema: public; Owner: abumuhsinah
--

COPY public.notifications (id, user_id, type, title, message, read, read_at, metadata, created_at, updated_at) FROM stdin;
5153d40e-01a9-4bc9-a2b7-7f12a540f7ec	61f94e76-5b10-459d-ac26-808f41bb10c2	APPOINTMENT_CREATED	CT_SCAN	CT_SCAN	f	\N	{"test_type": "CT_SCAN", "patient_id": "61f94e76-5b10-459d-ac26-808f41bb10c2", "appointment_id": "15d3c7fd-1fe4-48b3-bc66-6a4c4cd5dd13", "scheduled_time": "2025-12-15T12:00:00+01:00", "diagnostic_centre_id": "7512431d-5dad-4f37-8873-3e8ea8264e1c"}	2025-12-03 17:21:13.243726+01	2025-12-03 17:21:13.243726+01
\.


--
-- Data for Name: password_reset_tokens; Type: TABLE DATA; Schema: public; Owner: abumuhsinah
--

COPY public.password_reset_tokens (id, email, token, expires_at, used, created_at) FROM stdin;
266583ec-0f5d-4c82-8bf4-cb480eb9bb5b	quduskunle@gmail.com	90574c40da3081a87399fc231223d41e94ff13588ae651b15063f287d70d94b6	2025-07-04 15:57:56.5608+01	f	2025-07-04 15:42:56.561304+01
f8dab654-4d6d-43d7-9d55-d956721c6fe0	quduskunle@gmail.com	16a909b953d1ad849671c325505dd36651d658af809e62187574d642537b0ae5	2025-07-06 17:53:22.174446+01	f	2025-07-06 17:43:22.180555+01
de79ad55-90b5-45b3-a398-ae5e5f509f21	quduskunle@gmai.comm	e81c16971de1579ed06482674463bb2c7c564bb46bf104c15a837debfa7fbbdc	2025-07-06 17:55:07.823423+01	f	2025-07-06 17:45:07.846799+01
b5b29d45-3831-4cf9-a75e-6987a0e21614	quduskunle@gmai.comm	2beded5eb144ee0cd6fda2660762501b94c8a36800ac2ee8250cd15b646ff452	2025-07-08 21:22:22.735433+01	f	2025-07-08 21:12:22.8644+01
535f188b-01af-4a5e-a595-cac25d86a0a6	quduskunle@gmai.comm	a44d2b0923bb4dbffaa15522ee5ba68deb92f9a2f6221cf5a1f12fa4e8656c15	2025-07-08 21:24:32.489921+01	f	2025-07-08 21:14:32.490506+01
aa017362-c184-4ffd-81f7-c140bbd2a8e0	quduskunle@gmail.com	fbbb8e45816eb76002bc14e7b710fc2374bd45bac3ec5d37d6a6bd041f797c60	2025-07-08 21:25:58.015196+01	f	2025-07-08 21:15:58.020173+01
33e75ebb-f51c-478a-b0ed-d6ac9a9b7957	quduskunle@gmail.com	72b1e22ebe00a5704ef37cdab61672dbf0acd0e8c830698372a100170e292d28	2025-07-08 21:29:05.51741+01	f	2025-07-08 21:19:05.518294+01
70e51549-6e4a-40ac-b1e9-2b663272ba77	quduskunle@gmail.com	1ea2ad4d46424a0c56d24c903322fc78608b59b44e85754a4d665ace91d33cfb	2025-07-09 14:56:30.786314+01	f	2025-07-09 14:46:30.790131+01
1eb9651e-8881-4002-a9c3-b4b5d3809439	kawtharadejoke@gmail.com	bd65065f0d82272f0a7b2e2ae7f2453486d93e2c01d222cc4ef196c0f867b1be	2025-07-09 14:56:59.42918+01	f	2025-07-09 14:46:59.429245+01
3723923d-8884-4df4-b7c4-b082bcf755b1	shola@gmail.com	8afe4797025bd4cb83f3abc42797350d3added3f049fdfb658af1e40078bf021	2025-08-15 12:12:41.599616+01	t	2025-08-15 12:02:41.659281+01
d4949bd7-6301-4745-a7e5-3e8875a7b6f6	shola@gmail.com	c4a029923ec8233292069001d08b5514c6b4b3a3c1baaaa5352d65f74212d16c	2025-08-15 12:18:18.69234+01	f	2025-08-15 12:08:18.693055+01
3f21c3c6-a863-4c86-9727-b500b5e97e2f	alade@gmail.com	ac0b1ae7b5db1eeb31981514e1cc13d0ef2ebe472fb4a39cb907278144dd7212	2025-08-15 17:37:39.745727+01	f	2025-08-15 17:27:39.746891+01
966a75f6-0266-4e12-afc4-8483e67f0121	alade@gmail.com	da62064d5745aefa2b44cec8fa413c3a04396786a0e8b89535b253877e668948	2025-08-15 17:38:49.377225+01	t	2025-08-15 17:28:49.380883+01
3003122d-52e4-4d64-a2c8-bd3ef6a5b5d3	quduskunle@gmail.com	ce375b3052e9e3e9878fa06f1272ed9dd2636a37f6aa836f7d03fb53e48f739a	2025-12-03 14:49:13.157513+01	f	2025-12-03 14:39:13.230802+01
4ef813e8-956c-4be1-a81e-bbba1173a679	quduskunle@gmail.com	13ece5b12b34e88ad7e5650bed77fd3328fdcf136f0e18d0e4b8d8bcf002be56	2025-12-03 14:53:45.476935+01	f	2025-12-03 14:43:45.479469+01
31c3a275-1ab7-4064-93a4-1ac45530db38	alade@gmail.com	1100de72416a32c87c588c5179cd0353515f717aa9957927cb5ddb30bb051ed1	2025-12-25 03:36:34.2492+01	f	2025-12-25 03:26:35.625932+01
274d8fb5-41e0-4c0b-a3b9-719cb9b3aea4	alade@gmail.com	c861912a725cdcb7616fdb7894d3ba200baff87b01e13a1155b48bac9dcb5b83	2025-12-25 03:36:33.610424+01	f	2025-12-25 03:26:35.573174+01
850b0dbf-ddd8-4edf-b4f6-d7a0b37078ec	alade@gmail.com	b7396d27e70b787c6d9e5b18435e9182afd72cc9d200069271773486c2592a04	2025-12-25 03:36:33.117683+01	f	2025-12-25 03:26:35.341454+01
d5bf92e1-47af-4974-bd19-2f045136fa13	alade@gmail.com	e891b6d17d1d40f7aa4d91ca9bf05c9d2d63b020c21d6e6d6d10881c668f9fc9	2025-12-25 03:36:34.340156+01	f	2025-12-25 03:26:35.573098+01
c5b8cadd-793f-4bbc-9cf6-ad2d8c13db9d	alade@gmail.com	6bc81050aaafda2f5ce63ddacb5bffd19b8bd0933e0c12a4c3faef4e17acd5fc	2025-12-25 03:36:33.601446+01	f	2025-12-25 03:26:35.584716+01
6603b239-05a0-42e0-a8ce-fc9a39bc8a3b	alade@gmail.com	4255e3531b6e1e4014bed4f2075efcadd70cb6fefa03d859091001d2885659af	2025-12-25 03:36:33.603402+01	f	2025-12-25 03:26:35.648423+01
cbd544e3-149d-43ba-90ad-61c29069f477	alade@gmail.com	1a8588ec68f1ad1dc4e58bae31429d384a11b9cb78736d5668a2c1b4b7bc6967	2025-12-25 03:36:34.433715+01	f	2025-12-25 03:26:35.762087+01
10b45921-e4c2-4781-bc9b-71671606ed6c	alade@gmail.com	ff7cf13658101beb2e40c4008bf138b0631e9da982959b05aa7d3635976f2492	2025-12-25 03:36:34.424145+01	f	2025-12-25 03:26:35.762484+01
b55e5622-4de3-481c-a19d-6c6a7db676fa	alade@gmail.com	75400046f1effe7e066df7f7ee8c4cae4d0b8aa7541b31c8d41ded8dbb19fa66	2025-12-25 03:36:34.298901+01	f	2025-12-25 03:26:35.792959+01
05f34649-fdd6-4e2a-8bf5-abb346b02443	alade@gmail.com	ec592ce5805245bc0356d2c04418b391b4a6b4c3af0165b1398307445364ca79	2025-12-25 03:36:34.487195+01	f	2025-12-25 03:26:35.793021+01
23f5c974-3abf-4c6c-9469-ca310dbde054	alade@gmail.com	8739181dc4759e8496f76d381f8d8ce31b0dce5650c81523fd931a22447288c4	2025-12-25 03:36:34.912773+01	f	2025-12-25 03:26:35.878616+01
89ebe87a-f5f1-4361-8a84-9787847c3264	alade@gmail.com	024f9b430b2f0c3d39bd2a5f54867c06671462c1b92ea330d9b1ef49bc8a2432	2025-12-25 03:36:33.855007+01	f	2025-12-25 03:26:35.890711+01
65f7b8a6-b820-4f62-9df6-acdb82faa099	alade@gmail.com	432575661bc53c8b72ab05bf0dfe7170fce30d802a1a06976ba97671d3fc63ee	2025-12-25 03:36:34.91225+01	f	2025-12-25 03:26:35.958096+01
642390e9-4b53-4af4-b711-630cf97bdb00	alade@gmail.com	a678d5aa004b458a74a1e69ccb92e8f1e614d6882be0e024e02a6f27b21b75f9	2025-12-25 03:36:34.912442+01	f	2025-12-25 03:26:35.96337+01
daddacf9-156d-4617-bdde-3f3a08d7a7b1	alade@gmail.com	c1328f0b120e81d8d4cd51e3e922240a95cfb5424b3abaa4240f45ad2ef0e1d6	2025-12-25 03:36:35.075675+01	f	2025-12-25 03:26:36.04211+01
37c667b8-6093-4a5e-b8e1-084a9b57c699	alade@gmail.com	c20128545c4403aa4275a077485ecd766a3083ce5f5f3ce972fd4874eb09dc99	2025-12-25 03:36:34.913557+01	f	2025-12-25 03:26:36.047976+01
1cc89fde-a515-484f-b2a6-34e696fd76c4	alade@gmail.com	6ca93def121f70630c458cfaa1ec83dec2f7f8a12cf4e19b8ab3f2e0b91a1781	2025-12-25 03:36:35.138938+01	f	2025-12-25 03:26:36.182094+01
48f09fc6-23ba-48a5-b7bb-6a80521e6047	alade@gmail.com	fd00046ad8730dd8948227b4c623f4a5499a82b46c70802c6e98d6d618073cb0	2025-12-25 03:36:34.912609+01	f	2025-12-25 03:26:36.217832+01
241efff5-1e67-4cca-bb51-9a1bee799727	alade@gmail.com	8f98bd3e068685b8d45c2b54f5bb925a84819acdc42b444d285759a1a542da49	2025-12-25 03:36:35.058275+01	f	2025-12-25 03:26:36.239635+01
c3e32fee-913b-451e-86d5-1a43921319d0	alade@gmail.com	72ea48dac2baf3347f0b562bf8a426e76e4900c888508b57aaac1339ecc497e7	2025-12-25 03:36:35.257393+01	f	2025-12-25 03:26:36.262909+01
73913405-b6f4-43e3-bf33-35fd21bbe434	alade@gmail.com	09abddd30b6f781ca4496d77d17d5393df7701a96c5de65410b516d5790d39cf	2025-12-25 03:36:34.638613+01	f	2025-12-25 03:26:36.262862+01
8339b050-4d5c-46c7-a03e-d8c4915c4515	alade@gmail.com	426ed6a0e32a5cdf8197c24707d4c5b6dec3d7b950f9b3f69c9b4335c8cd81ce	2025-12-25 03:36:35.223084+01	f	2025-12-25 03:26:36.441678+01
35871c8e-9f8e-4631-8d77-71b417bc5d4f	alade@gmail.com	516d01f0ea6b8b7be2b444efcb975214241d51047759d68c04f2c223bec7304e	2025-12-25 03:36:34.9933+01	f	2025-12-25 03:26:36.663803+01
ba18df8b-4e66-4ce3-ba21-7502bf585f10	alade@gmail.com	9e74661df86f0d7f2716575dd514aea2c326ef2841a78f4aae38f1b08d91f692	2025-12-25 03:36:36.69463+01	f	2025-12-25 03:26:36.714409+01
63d7995e-e431-4907-a72d-4b5032ae625d	alade@gmail.com	604b851dad783f4955c2ac44c687b27a293b14c005498ef16efad5c1e817a88b	2025-12-25 03:36:35.227013+01	f	2025-12-25 03:26:36.672142+01
8e97b9d6-b05a-4477-a76a-571d47e8099f	alade@gmail.com	158aca7159c55946483ad78f243a20f3bdd872f9a6c545bd059b44af4fa06f0f	2025-12-25 03:36:36.695137+01	f	2025-12-25 03:26:36.714409+01
26450bf7-d433-4fa1-9357-50cedc3b6ca4	alade@gmail.com	07fe27d2c41cf95491d82b56d31681c5aee642fd2e3025673c3b6ac52d0ded2e	2025-12-25 03:36:37.018116+01	f	2025-12-25 03:26:37.018308+01
eda114bd-dbaf-4d33-af51-b35336c52f26	alade@gmail.com	8ea0f6e4809670cc8fc29d62f27b6455e8a7e79e9ab5ef68d8f82e8edb86ac2c	2025-12-25 03:36:37.168194+01	f	2025-12-25 03:26:37.168302+01
cb6bf081-daf1-43f6-9d37-ec4f5ffa7cf2	alade@gmail.com	0e6224adffef6815c64c29d25be16e259a65480bd842a2d04f29f8a4ef2fd19b	2025-12-25 03:36:35.308756+01	f	2025-12-25 03:26:37.177532+01
325e23de-e909-45d5-b481-b4b07de25390	alade@gmail.com	3593c2ee1c225603e60be4fb5cfded5c9a1b7606bc9e117ae39667c77c88b442	2025-12-25 03:36:35.308888+01	f	2025-12-25 03:26:37.216519+01
951393c3-58dd-4e66-a075-630692c479de	alade@gmail.com	61286f26530bc0cee0d102a13a7c92f599d885dcd6067d54f734c37b7d651394	2025-12-25 03:36:37.193824+01	f	2025-12-25 03:26:37.218288+01
61a39176-9ee1-4096-ab73-7ee47b01cb4d	alade@gmail.com	959af50b5bb61f3058b9ba07c57d2f079c908d1514c399a28180b2223e99a8bb	2025-12-25 03:36:37.194038+01	f	2025-12-25 03:26:37.219544+01
8661c9bb-d049-46e9-9e18-f8fb2bc09e2f	alade@gmail.com	7a3a6c36c994e11da91a305edbf3355b8f5d97e6db1637567ffb1e41dc6e975b	2025-12-25 03:36:35.339454+01	f	2025-12-25 03:26:37.229875+01
87ee0850-016f-4756-9c0c-43f664ba021b	alade@gmail.com	7daef6239e4907186822b332cc019792569c743bea9a1ef949cf47d94dd8b8c2	2025-12-25 03:36:35.583708+01	f	2025-12-25 03:26:37.235324+01
08a38e4c-47c7-4ec9-91f9-d7a0898ec7d6	alade@gmail.com	b7bb68c23f6fd3e7ff2f4491b2095231214903e172eb47fcae9d8b1ebf19c127	2025-12-25 03:36:40.536985+01	f	2025-12-25 03:26:40.537461+01
c04cea54-097d-43a7-a34d-40ae39b902e9	alade@gmail.com	3bc1387d1fbfa6ee89f84b81a4d0e6f1260146d49a8aadf34549ac48f0e42a7d	2025-12-25 03:36:40.692171+01	f	2025-12-25 03:26:40.692257+01
c226ecf7-3649-416a-9324-bba815f5356d	alade@gmail.com	c284cc8597e449e16bd88c80842a0d6e86aa344973a2df5c89210682e571be1b	2025-12-25 03:36:40.88154+01	f	2025-12-25 03:26:40.881694+01
9fa92694-5dd0-4045-a2af-9fa7bca76dae	alade@gmail.com	7dedf4fb6b502af9a72a9d029e32e237985e230df86cd203daf07b184bef4741	2025-12-25 03:36:52.754411+01	f	2025-12-25 03:26:52.755728+01
3208fe34-bcb2-467d-a9b1-97828d8a1f3a	alade@gmail.com	23a749ddbc99d1875a5e28afe53ebd048d3235e1a271fb3f0245373b47d6d5fe	2025-12-25 03:37:22.817272+01	f	2025-12-25 03:27:22.829501+01
e99915d9-6a4a-4def-8ab9-dc10968fa3a8	alade@gmail.com	1a304012cae7a41ff31c9906181e896ae7a115fd329c07457c7b313268fa544c	2025-12-25 03:37:34.218006+01	f	2025-12-25 03:27:34.218226+01
23719a73-fe4a-4524-a3bd-672323ed62d0	alade@gmail.com	5779bfd23817f007a22cb24a19eba9381fce7961b5e47892b360ae5e975605d4	2025-12-25 03:38:09.086197+01	f	2025-12-25 03:28:09.086572+01
89d6c5fa-7d0a-4798-90d3-1940c573893d	alade@gmail.com	096f680224f51dda477a2f13c090702b06013587db04bbc8e920e4395e1231ce	2025-12-25 03:38:20.365087+01	f	2025-12-25 03:28:20.365164+01
489a1b80-92f0-4c94-af1f-c21daadc1724	alade@gmail.com	bba92855c4711a6a5d431f5b54916c313e34259b078da327181e449aaff76458	2025-12-25 03:37:40.788814+01	f	2025-12-25 03:27:40.789272+01
568e8c18-6ff7-43c7-a23b-c4e31edbd6b2	alade@gmail.com	a6ba3643dd8972cc0bc8495ab7cde729adc131a7dd0cc378dd0404e4b151026c	2025-12-25 03:37:42.593062+01	f	2025-12-25 03:27:42.593149+01
58a49ecb-09ef-44a3-9d61-27bd117ae86d	alade@gmail.com	ca63b3a9d20de325a21c2fb0707c24ef32b11a051e0f1f28a7178554a76f6680	2025-12-25 03:37:43.294393+01	f	2025-12-25 03:27:43.350017+01
32a4ddcb-9fd5-4d84-bf6d-444f842379e4	alade@gmail.com	74c582f36e1afaede4c546bb309a688e5f05c3b0a1a450d7d9cdd527ec58b8d1	2025-12-25 03:37:43.371011+01	f	2025-12-25 03:27:43.371106+01
0bcf2b8a-22db-46d1-8d99-dfe43fc027bf	alade@gmail.com	038a25d0deb482d5c62d22ff4d9e001090ee4240dbae62ebe18ad3817e93463e	2025-12-25 03:38:23.679828+01	f	2025-12-25 03:28:23.680271+01
26ecf4d1-fd4b-4238-a0ad-da4d675621ec	alade@gmail.com	b297b62225155cb80ea653d6a69045453b092a37f9fdb982776fd0d02651bf01	2025-12-25 03:38:36.329103+01	f	2025-12-25 03:28:36.329195+01
f0e4a26f-54a8-43c0-a812-fe27255d2125	alade@gmail.com	df310b123033e336ad47b1ccb84b3cd0ec53325116bb86004ada57de98ddea90	2025-12-25 03:38:50.97781+01	f	2025-12-25 03:28:50.978873+01
6671e0a1-d95d-4f19-bce5-69ff1f533ffa	alade@gmail.com	3f06cf687cd4682e805d1e1fcdb409abd3fbce9ba1c61b288c4be289b4270a64	2025-12-25 03:38:59.988515+01	f	2025-12-25 03:28:59.988577+01
c8118cc0-81c0-4e64-bc67-fe5890a1b1a9	alade@gmail.com	b55aae57ca95cc7aff16e0a8fd062d7d3136aacb11271a55bcf9f6e53146a7cd	2025-12-25 03:39:01.149102+01	f	2025-12-25 03:29:01.149174+01
0179e565-8207-47c7-a1ef-9e52ae4e4234	alade@gmail.com	7f5b9098825a042f87b0d8d9132cbf9427765b4c73713e09ac0d9552af191db6	2025-12-25 03:38:43.343528+01	f	2025-12-25 03:28:43.431741+01
011f247f-60fc-42bc-a395-423ce11a5deb	alade@gmail.com	13ddf1de954005fd6976eb8fb38f0b299b47d0f3661e149ee758179466180276	2025-12-25 03:38:50.40374+01	f	2025-12-25 03:28:50.404164+01
39ce6fc0-2328-447f-b8a9-0d3b699c782b	alade@gmail.com	4fd0edde1eeece027dc7f9cde93a5c434d7722907c139908fc45fc2118498fe6	2025-12-25 03:38:50.444046+01	f	2025-12-25 03:28:50.445277+01
fe1a2335-add4-49d5-9c43-035cb45451f5	alade@gmail.com	04c8fef6ea248ba316e89afd5389dd7c9811e6bcebbfc33e38bc6cc733b921e6	2025-12-25 03:38:50.942071+01	f	2025-12-25 03:28:50.942166+01
e021141a-ec77-4d46-83ee-8253d2417e7f	alade@gmail.com	a9567ee59dc14e1515d387cdf8979f475a0ecf1e7afcc14061402e042243ec85	2025-12-25 03:38:51.300367+01	f	2025-12-25 03:28:51.300493+01
2861cf8d-3286-4f9c-9391-b8b743ab0e9e	alade@gmail.com	de1c5675ad4678fc89df54b7126b17edeea8f3407845c088bfe516762d63b198	2025-12-25 03:39:36.544844+01	f	2025-12-25 03:29:36.544935+01
b9e4ea5a-2ac4-45d9-a952-ae30f40cbe70	alade@gmail.com	5f2115bb2336eab64c17c3d8b2ae57039c4cbcd274adf9b0f737ee97b4caed7e	2025-12-25 03:39:40.13309+01	f	2025-12-25 03:29:40.133169+01
206c7714-ed77-49b7-8559-984c5d1dfdbd	alade@gmail.com	d2b3fb01035fdabce4921cc3e19e31f9e836377f293820b96f8e61b8c83915b8	2025-12-25 03:39:50.635587+01	f	2025-12-25 03:29:50.636757+01
aa75a593-2c46-4e4a-8d16-264a8d42de4a	alade@gmail.com	7fe4940065237f7b4ea1880ffb41cd79181142f79c83b3e6d7748d8d0e669701	2025-12-25 03:39:51.479666+01	f	2025-12-25 03:29:51.479742+01
a74b2678-a047-43af-baa7-895afb6bcec6	alade@gmail.com	acc5456e152fac1e6322f854ad5989b60782025b435c9858ff3fa6e57a416e59	2025-12-25 03:39:52.936255+01	f	2025-12-25 03:29:52.936329+01
9fe7311d-13a3-4c34-b9c8-5ed7571013a0	alade@gmail.com	f3d192eff4f6f39fc16222be9c0a6ab9aa652b09d2400d0c4348cf765b55586a	2025-12-25 03:40:01.177637+01	f	2025-12-25 03:30:01.179482+01
6042fe66-978f-436b-9585-4025c6a96e94	alade@gmail.com	8435c42751b705e9cb9682e43ef597173899587ba0f943126800baa22c71fe00	2025-12-25 03:40:12.112681+01	f	2025-12-25 03:30:12.112817+01
7f532786-8a71-4c28-ba9e-282733462a6e	alade@gmail.com	0912089b7179241fc2eafe861f1e955b7d1337ca82d104d2aa5f27feefcfa51c	2025-12-25 03:40:13.036706+01	f	2025-12-25 03:30:13.037467+01
91c5f080-f39f-44ab-a740-8dff86ae88f3	alade@gmail.com	76d347b2788ae9bd2388ce39d497711ab218822d15bd0054b51453b4c001fefc	2025-12-25 03:40:14.048832+01	f	2025-12-25 03:30:14.048932+01
6d4f6d9a-e379-4430-80b4-412acc71c569	alade@gmail.com	b3ebb4ff7fbae64e4a6e91c69ae334e6146f6c1004033d6cda3da8f7e9221203	2025-12-25 03:40:14.049107+01	f	2025-12-25 03:30:14.049212+01
143301f3-01c6-413b-9609-b8688229a8bc	alade@gmail.com	f0a5408fd4cf5e934ad03f5f65a77a1f448b4784363dac8e1abd2d805e309ff5	2025-12-25 03:40:16.081604+01	f	2025-12-25 03:30:16.08186+01
8b9108a4-0229-4b41-9013-aa86e2392814	alade@gmail.com	bac96775b51318249784af4cb16334f44af1052281691b6d22539c5b28f1b7ad	2025-12-25 03:40:16.180323+01	f	2025-12-25 03:30:16.180521+01
8780b9ce-cb87-4648-a478-d5fbcf848b1c	alade@gmail.com	6eab796817ddcd949e82ae7ee922d82be1c2a60e93cef28ba287fbee9b5cee75	2025-12-25 03:40:16.198036+01	f	2025-12-25 03:30:16.19816+01
1595bd4a-0fe8-4a25-a52c-b65985c6dd8b	alade@gmail.com	745b2c23753bf7bf80e6d6b01f830877ebcce6ab307876c903854f275eb11485	2025-12-25 03:40:16.488921+01	f	2025-12-25 03:30:16.489027+01
932c770f-accb-49a1-a57d-1b6c112e6b42	alade@gmail.com	3a4a765af3f279d71d8d33fcdd812f768a8d9349f5d083b35f98da634e69b507	2025-12-25 03:40:19.727998+01	f	2025-12-25 03:30:19.72931+01
1bbddbc3-55c9-4d3c-94f7-1227e6ceb942	alade@gmail.com	c240256e88fc56a8f3902ec3ee61bf66e7fb2cbcfad8e59a2690477e3ac73e5f	2025-12-25 03:40:30.232269+01	f	2025-12-25 03:30:30.232344+01
2078f288-c260-4b64-bcec-89678d78d7e5	alade@gmail.com	98f0ae1b9e16cafb7fe40759c00ab6824cacb7b8f96ff183a998320a25db1581	2025-12-26 03:14:49.628895+01	f	2025-12-26 03:04:49.643408+01
efb1b2a4-6fa7-463c-901d-efaed08fea4b	alade@gmail.com	e60a86da91b93031dc906a1ee33a5760d3571eb4b4c3303969837b36a5ba6408	2025-12-26 03:14:49.639328+01	f	2025-12-26 03:04:49.643282+01
abaac466-ea26-46ad-8f09-cf4b8daac75c	alade@gmail.com	d76948d54ddf2f8a638c112ab11d5e3becd47e8da42a8354f468719e7cbfa8a4	2025-12-26 03:14:49.625213+01	f	2025-12-26 03:04:49.643229+01
298f8525-f2de-4656-94b5-5b7fd45bc9a3	alade@gmail.com	1463bf3f678397d0dbdb292703d36d837ae9206b48be7ba58d299495f717bdb6	2025-12-26 03:14:49.659679+01	f	2025-12-26 03:04:49.663625+01
2fdc39de-7ea4-4749-a08b-bfd74c5c3685	alade@gmail.com	715b367ae70b1b2dae07b3c72c52cc586a35e5206de22846b3c952391d8f7102	2025-12-26 03:14:49.625605+01	f	2025-12-26 03:04:49.643149+01
dcac4583-9f4f-45e0-85c4-40d0d44d8497	alade@gmail.com	b147942ec9ebbc65adcf49bf87e1dcfeba0f59a71b4396aab6f9b5feb884797d	2025-12-26 03:14:49.883449+01	f	2025-12-26 03:04:49.889525+01
b60ed735-d6b4-4ca5-929b-bedb06d2335d	alade@gmail.com	0fdbd744d33bf386fc4dc1913202813b0dc19d2b36a0e7f75521856838fa3ac3	2025-12-26 03:14:49.889951+01	f	2025-12-26 03:04:49.894216+01
3f54ed3d-8393-47e0-9280-ee7092cc4204	alade@gmail.com	bd5a0c7e6b15c6217e4e6fe0f81a55878ec5d9fba76d79ef7a46a75e5b948b41	2025-12-26 03:14:49.89337+01	f	2025-12-26 03:04:49.896011+01
e499783b-9ec4-4188-a75a-a745e776e47a	alade@gmail.com	b73866f3b2b564b8bd5ed74321d96137c7fc67c6e897007fdea5a95da6911ea0	2025-12-26 03:14:49.896142+01	f	2025-12-26 03:04:49.901501+01
56dd69c7-3d5d-4523-9a74-c9c2540bc796	alade@gmail.com	8d71e75b82f405dc3d33e17997444a89853dbb002cb643fadcc6efe89795bfa9	2025-12-26 03:14:49.923988+01	f	2025-12-26 03:04:49.924107+01
35150f1e-6e7f-4e46-814f-378104746e6e	alade@gmail.com	b205d7b21032d4a8bb2e9c70c23313de66a9d25590adf9958a74d6ad8a149916	2025-12-26 03:14:57.060053+01	f	2025-12-26 03:04:57.060169+01
b5a98675-8a76-432e-b40c-84977734857b	alade@gmail.com	a47bdad0bd8fec99fa1c0572e106054a4595e88f9dcad586877af681d243f84b	2025-12-26 03:14:57.059969+01	f	2025-12-26 03:04:57.060165+01
9fc086b5-464c-4b7e-a81f-87616b575962	alade@gmail.com	8709b59371cdee4b304027e8284b0df47ae1bca93736ca56b5281e7a117558e7	2025-12-26 03:14:57.06146+01	f	2025-12-26 03:04:57.061669+01
154bb8b8-a006-48dc-8144-fd86e3e98899	alade@gmail.com	e1d3759220dd8357cd577a15edb2350b112d82f3c841fad78c8e47e56e1612c4	2025-12-26 03:15:02.876076+01	f	2025-12-26 03:05:02.876371+01
30a6b728-6260-4903-9841-82083e4ea56b	alade@gmail.com	d541a80f7a7833796a449bb1d71e9fda1d5da12d79732b92fe05ec783f0a2cb4	2025-12-26 03:15:06.078972+01	f	2025-12-26 03:05:06.079052+01
4b8e8961-f94e-48bf-870e-c37ca3186d38	alade@gmail.com	aa737e46ef71d24e05b62e541732bd4bc9f997c1240644a58494ab3812a949d0	2025-12-26 03:15:09.276839+01	f	2025-12-26 03:05:09.277218+01
9bd3882f-42bd-4347-9037-6c36e5bb9282	alade@gmail.com	c3bea42590ebcb9413b83881c5161ee187098ff90bdda3ec03ac53fbaed1d645	2025-12-26 03:15:11.124934+01	f	2025-12-26 03:05:11.125096+01
c1d2f28b-ed84-4097-a569-19f98b0891b2	alade@gmail.com	5c5defce2b079a2ecb0b59f1f56d283268f0af5d50244ca48be739d1dde67c58	2025-12-26 03:15:17.344227+01	f	2025-12-26 03:05:17.51147+01
26d228f0-f68d-4a0d-a228-3f852f6a2ff4	alade@gmail.com	70cd2df6400c20d84870a3855e52628e8062d83279b9c47710e5c0077ba67d3c	2025-12-26 03:15:19.345489+01	f	2025-12-26 03:05:19.358567+01
5dc7e365-b691-4be1-bd6c-6aa5b8388680	alade@gmail.com	8dfd280d0fbce79ca4bb76a7ca9f566237fbbc4d828ece8560e63d685cac69ce	2025-12-26 03:15:22.197262+01	f	2025-12-26 03:05:22.204908+01
d6619ab6-6e69-4034-bf30-0a2b59a57a5e	alade@gmail.com	b49858d202f5de7f6d54cd9811a7ff7bfa6a37d32f5c04c10409b4ccb36b5727	2025-12-26 03:15:23.204901+01	f	2025-12-26 03:05:23.215449+01
bbf554fa-ab1b-49ba-b527-6ce2714f972e	alade@gmail.com	881afcd7fb11aab06a17e37be86766aeefc872816b8691ee20d38dfc5053d60d	2025-12-26 03:15:27.255099+01	f	2025-12-26 03:05:27.822464+01
b77ef825-3858-4223-9c89-1998eef7b4e2	alade@gmail.com	e337e112b6a7bbbbef2013c4d24234d6c3c86aacf67dd7bc690585f6829153cb	2025-12-26 03:15:27.922141+01	f	2025-12-26 03:05:27.980298+01
60b9a328-dcda-4f6a-a0f3-74ef13d57d8e	alade@gmail.com	1b951a80ff03259b5413e4508ddf57d8612928f14fb05a75be03a7a4088365bc	2025-12-26 03:15:37.003828+01	f	2025-12-26 03:05:37.004024+01
920702c4-a65b-4d27-a41f-f99b4102b117	alade@gmail.com	4f092ba99e343d944f77514ff6bf139c9d8e4d64eac3965155fd447b9d95a080	2025-12-26 03:15:40.773963+01	f	2025-12-26 03:05:41.619485+01
2b0123d4-e65b-4707-b0ab-4880b1cba7b6	alade@gmail.com	61b70d7ca6e6464ed9b7bc6e14bf537a75501036cf2819670e45cbe74508490d	2025-12-26 03:15:43.409199+01	f	2025-12-26 03:05:44.360153+01
785cfadc-2adc-41aa-85ca-d8a54785370a	alade@gmail.com	03a97a38b2db1083bf3b4c7a6464569e00e16af91977c891806d47d3b9b9b6a2	2025-12-26 03:18:04.320578+01	f	2025-12-26 03:08:04.46322+01
f1384855-7b61-49f3-8a72-e0ec8a0310d6	alade@gmail.com	43041a8916c3161a178961296bb5a4c3b00dd0b6b286141355944722970305b5	2025-12-26 03:18:04.432175+01	f	2025-12-26 03:08:04.512244+01
8a83a1f4-6060-436a-8b06-8359002ac0c0	alade@gmail.com	3980b17ae63e4d48ad8be2e1ba231f1737dd3ca1a14aecc58bc9ed7379020c7d	2025-12-26 03:18:04.512177+01	f	2025-12-26 03:08:04.512754+01
6f71ec49-fc71-4fe4-88df-7bbca8b16bcd	alade@gmail.com	edccd590945ffda631918ae5b9f6e221b883624e3ee44fcb90037f00682a17a5	2025-12-26 03:18:04.550997+01	f	2025-12-26 03:08:04.574677+01
9a3e3e55-1367-45a5-ad38-430565584c5d	alade@gmail.com	b7e26cc78e6b976771ef6eae0166e2417ed380ed5df8eecfffe25c02d9933da6	2025-12-26 03:18:04.601928+01	f	2025-12-26 03:08:04.608787+01
5b9de9ae-1ab6-40c6-8ffd-5f583452ea13	alade@gmail.com	9fd8ce3236485f649fc9e4d7e602bd6a16946a951585cbfb51d15c59f01f9762	2025-12-26 03:18:04.249573+01	f	2025-12-26 03:08:04.61221+01
ee9a610a-4c0a-465c-bf49-636ac3990d31	alade@gmail.com	0ab269894d920a1dd4a829c91bf86ec782af9802a39f2345455f3c071816383c	2025-12-26 03:18:04.362822+01	f	2025-12-26 03:08:04.681035+01
48611e50-61eb-4553-8ad4-6ceae886490f	alade@gmail.com	2497484fb72dbaa06d2a11b5a7e113d335bd07d1772a04777b4c9a60ac07f0fd	2025-12-26 03:18:04.319867+01	f	2025-12-26 03:08:04.684861+01
66d0682f-6e35-46a8-8932-02658e3336c2	alade@gmail.com	29728f5823a997c26e0bd51020caa33f404bcbeab04a6140832c52fb121a955f	2025-12-26 03:18:04.408458+01	f	2025-12-26 03:08:04.714786+01
ceb85d1b-81de-48ce-a413-110d2e182e03	alade@gmail.com	d7046d8e48ba57d9794d3325f9833c81ba09a8b0723257b102151653cb311493	2025-12-26 03:18:04.551043+01	f	2025-12-26 03:08:04.723168+01
ca7a1fed-0608-4975-a5c6-eab2b437d750	alade@gmail.com	62af8b09312e028d9869c5d179260cebc62fdd15453869fd966e51d389be701a	2025-12-26 03:18:04.408524+01	f	2025-12-26 03:08:04.723146+01
c68c4231-718f-46fe-a24d-2756699ef1ff	alade@gmail.com	25b7305a95640108286a3d8590773c18d00431ea11d1b3b1ed2273d221d42122	2025-12-26 03:18:04.55095+01	f	2025-12-26 03:08:04.724745+01
75015707-423f-4168-a5ff-d04b77152f89	alade@gmail.com	aa2c09ef4d18a03c526a7f5016f5eba8828f10b86230752c7afa68787acfeebd	2025-12-26 03:18:04.348429+01	f	2025-12-26 03:08:04.74537+01
085c8563-cfb3-4383-abf3-65b12cfd4e30	alade@gmail.com	3e71e6e28754f19f5b4bafb00df2b8a3125b384ce9ef0569cb805d7cb524bfde	2025-12-26 03:18:05.261914+01	f	2025-12-26 03:08:05.321634+01
8fcfa597-8293-4968-a7c3-f17cdc85e005	alade@gmail.com	91549a0db0f958b9d3b75cab297973d27ad2e616719c977fd282e89324878395	2025-12-26 03:18:05.543226+01	f	2025-12-26 03:08:05.543406+01
7b87d798-a627-4322-8a21-addf01610cdc	alade@gmail.com	6015e4904d81a87a80d75a2038fbf4c0b3dfeb7174c51f64af2e6f6d56fda030	2025-12-26 03:18:07.387062+01	f	2025-12-26 03:08:07.387258+01
fa06fd3b-4087-40b8-83a6-3655b1ff9409	alade@gmail.com	e50bd5f6fc50fb6ca4aa843fb7134b5416eb72c817bbadde25c9e42a4958246c	2025-12-26 03:18:43.377801+01	f	2025-12-26 03:08:43.380889+01
9658a5d8-5f6b-4143-880c-0111644d59d8	alade@gmail.com	cfb4282f79ddad1fe02777a3f7d1b51d255edc27333c55cbf94b668491740103	2025-12-26 03:18:44.477385+01	f	2025-12-26 03:08:44.477509+01
3c311c77-3ad0-460e-9c2d-21631f1c91f7	alade@gmail.com	76ccb4fa8d380313776bb2f3886b72bf731757c2ffc221f2407e984e995cfd44	2025-12-26 03:18:45.282539+01	f	2025-12-26 03:08:45.284196+01
70ecc88b-96f9-47d6-b4c4-6ad6cc9518eb	alade@gmail.com	ae5162871ecb40ed32cb70952a4e4d090c436627d0833883dbc78e238ee280e2	2025-12-26 03:18:07.446546+01	f	2025-12-26 03:08:07.448774+01
0d1057e5-0285-45e9-805f-882f78634c4d	alade@gmail.com	2d3e5ec144f0c692daf214ff98d5895e59062a1133cea7edd24b7d0d1361fe54	2025-12-26 03:18:07.480148+01	f	2025-12-26 03:08:07.480413+01
cf0dd816-ee06-48b5-9417-304cb6232f2b	alade@gmail.com	27d1008f4fde933c371c9c3c4a4620b76aa47bea54703c8b7d48b989c32dcea8	2025-12-26 03:18:07.538091+01	f	2025-12-26 03:08:07.538243+01
9818983b-614a-4dd3-ae5a-efd88e82e634	alade@gmail.com	1f3805b6895674b6ddb9c484dbc3cc63e67f98caf52321733ef8cbc818d90514	2025-12-26 03:18:04.345547+01	f	2025-12-26 03:08:04.636222+01
\.


--
-- Data for Name: payments; Type: TABLE DATA; Schema: public; Owner: abumuhsinah
--

COPY public.payments (id, appointment_id, patient_id, diagnostic_centre_id, amount, currency, payment_method, payment_status, transaction_id, payment_metadata, payment_date, refund_amount, refund_reason, refund_date, refunded_by, created_at, updated_at, payment_provider, provider_reference, provider_metadata) FROM stdin;
9f4dd84d-59c6-4f79-b22e-1ca95d696490	458c1897-1a6d-4823-82ab-e121ae8ea407	61f94e76-5b10-459d-ac26-808f41bb10c2	23300c18-8ebb-43cf-be24-398f058a54ab	45000.00	NGN	card	success	MED-458c1897-1a6d-4823-82ab-e121ae8ea407-20250704213620	{"fees": 0, "amount": 4500000, "status": "abandoned", "channel": "card", "paid_at": "", "currency": "NGN", "customer": {"id": 289794910, "email": "quduskunle@gmail.com", "phone": "", "last_name": "", "first_name": "", "customer_code": "CUS_xian64nuu5l004i"}, "metadata": {"centre_id": "23300c18-8ebb-43cf-be24-398f058a54ab", "test_type": "CT_SCAN", "patient_id": "61f94e76-5b10-459d-ac26-808f41bb10c2", "appointment_id": "458c1897-1a6d-4823-82ab-e121ae8ea407"}, "reference": "MED-458c1897-1a6d-4823-82ab-e121ae8ea407-20250704213620", "created_at": "2025-07-04T20:36:24.000Z", "authorization": {"bank": "", "brand": "", "last4": "", "exp_year": "", "card_type": "", "exp_month": "", "authorization_code": ""}}	2025-07-04 22:03:19.876099+01	\N	\N	\N	\N	2025-07-04 21:36:20.246324+01	2025-07-04 22:03:19.876099+01	PAYSTACK	MED-458c1897-1a6d-4823-82ab-e121ae8ea407-20250704213620	{"data": {"reference": "MED-458c1897-1a6d-4823-82ab-e121ae8ea407-20250704213620", "access_code": "2e7p6d00texvfdr", "authorization_url": "https://checkout.paystack.com/2e7p6d00texvfdr"}, "status": true, "message": "Authorization URL created"}
44e4d095-1d50-4e5a-b14e-ea1aa157a199	2031fcf1-9b6f-489a-a5ce-5f1869afd15d	61f94e76-5b10-459d-ac26-808f41bb10c2	7512431d-5dad-4f37-8873-3e8ea8264e1c	45000.00	NGN	card	success	MED-2031fcf1-9b6f-489a-a5ce-5f1869afd15d-20250904155724	{"fees": 0, "amount": 4500000, "status": "abandoned", "channel": "card", "paid_at": "", "currency": "NGN", "customer": {"id": 289794910, "email": "quduskunle@gmail.com", "phone": "", "last_name": "", "first_name": "", "customer_code": "CUS_xian64nuu5l004i"}, "metadata": {"centre_id": "7512431d-5dad-4f37-8873-3e8ea8264e1c", "test_type": "CT_SCAN", "patient_id": "61f94e76-5b10-459d-ac26-808f41bb10c2", "appointment_id": "2031fcf1-9b6f-489a-a5ce-5f1869afd15d"}, "reference": "MED-2031fcf1-9b6f-489a-a5ce-5f1869afd15d-20250904155724", "created_at": "2025-09-04T14:57:26.000Z", "authorization": {"bank": "", "brand": "", "last4": "", "exp_year": "", "card_type": "", "exp_month": "", "authorization_code": ""}}	2025-09-04 16:05:11.574688+01	\N	\N	\N	\N	2025-09-04 15:57:24.954987+01	2025-09-04 16:05:11.574688+01	PAYSTACK	MED-2031fcf1-9b6f-489a-a5ce-5f1869afd15d-20250904155724	{"data": {"reference": "MED-2031fcf1-9b6f-489a-a5ce-5f1869afd15d-20250904155724", "access_code": "x3af2l9ijfb1yhk", "authorization_url": "https://checkout.paystack.com/x3af2l9ijfb1yhk"}, "status": true, "message": "Authorization URL created"}
f5c71ae1-7a79-4c2e-9f5c-e0877349f844	15d3c7fd-1fe4-48b3-bc66-6a4c4cd5dd13	61f94e76-5b10-459d-ac26-808f41bb10c2	7512431d-5dad-4f37-8873-3e8ea8264e1c	45000.00	NGN	card	pending	MED-15d3c7fd-1fe4-48b3-bc66-6a4c4cd5dd13-20251203172113	{"data": {"reference": "MED-15d3c7fd-1fe4-48b3-bc66-6a4c4cd5dd13-20251203172113", "access_code": "qosztm3pcd3qwpk", "authorization_url": "https://checkout.paystack.com/qosztm3pcd3qwpk"}, "status": true, "message": "Authorization URL created"}	\N	\N	\N	\N	\N	2025-12-03 17:21:13.243726+01	2025-12-03 17:21:13.243726+01	PAYSTACK	MED-15d3c7fd-1fe4-48b3-bc66-6a4c4cd5dd13-20251203172113	{"data": {"reference": "MED-15d3c7fd-1fe4-48b3-bc66-6a4c4cd5dd13-20251203172113", "access_code": "qosztm3pcd3qwpk", "authorization_url": "https://checkout.paystack.com/qosztm3pcd3qwpk"}, "status": true, "message": "Authorization URL created"}
\.


--
-- Data for Name: schema_migrations; Type: TABLE DATA; Schema: public; Owner: abumuhsinah
--

COPY public.schema_migrations (version, dirty) FROM stdin;
70	f
\.


--
-- Data for Name: users; Type: TABLE DATA; Schema: public; Owner: abumuhsinah
--

COPY public.users (id, email, nin, password, user_type, created_at, updated_at, fullname, email_verified, email_verified_at, phone_number, created_admin) FROM stdin;
b0a926b4-e2bb-44d7-98a7-d3185b1fa4a0	boluwaife.muhsinah@gmail.comm	\N	$2a$10$huzb.DGDB4tHxV7nfAC3Fe5d5/16HPEUOGGcZn3jdO8z8KhvKi2Sa	DIAGNOSTIC_CENTRE_OWNER	2025-07-02 18:56:30.966075+01	2025-07-02 18:58:56.893654+01	\N	t	2025-07-02 18:58:56.893654+01		\N
8226bc24-6a44-4fe2-9995-dae18d63624a	boluwaife.muhsinah@gmail.com	12345678901	$2a$10$3kWPm1cocTvrBMa5gfytlOfMFLom5fpAM/NRYLsCEIQ/v26.2E77O	DIAGNOSTIC_CENTRE_OWNER	2025-07-02 18:49:54.231597+01	2025-07-02 19:00:39.785662+01	Muhsinah Boluwaife Abdul-Quddus	t	2025-07-02 18:59:08.449715+01	+2347031187445	\N
d821f57f-173b-49cd-8731-516b418aabdc	quduss@gmail.com	\N	$2a$10$YZdQ1hi36I5NLyKdY./.ZOWGXfage3N7V8w4hE79gWDL.pYsDXs9e	DIAGNOSTIC_CENTRE_MANAGER	2025-08-11 21:40:56.602727+01	2025-08-11 21:40:56.602727+01	Oyinlade Bonuola	t	\N		8226bc24-6a44-4fe2-9995-dae18d63624a
8b858a1b-6fa7-4e1d-bb9b-fda1f4696631	shola@gmail.com	\N	$2a$10$hdhWP1BDCsswl2pfMuJz3.JwvvADo8gBBqfUvHVnpDYRXHpArKfEW	DIAGNOSTIC_CENTRE_MANAGER	2025-07-02 20:55:40.299855+01	2025-07-02 20:55:40.299855+01	\N	t	\N		8226bc24-6a44-4fe2-9995-dae18d63624a
8f2e07a6-9b8b-4dbb-9722-08b4db84a5ef	alade@gmail.com	\N	$2a$10$4xviVaCqFkJcGpJDUzs8Luut6vR8E532OjjkAMYgAwtdfwaMlaeT.	DIAGNOSTIC_CENTRE_MANAGER	2025-07-03 19:34:24.019227+01	2025-07-03 19:34:24.019227+01	\N	t	\N		8226bc24-6a44-4fe2-9995-dae18d63624a
b1941b51-d74e-4fae-b90d-056ecab9554b	example@diagnoxix.com	\N	$2a$10$gHPlTkI/23lWOseAMcrOcO6lV/z56.SrZ8hCQt19BRkurmqSCDIQ6	PATIENT	2025-08-27 11:11:04.561651+01	2025-08-27 11:11:04.561651+01	FirstName LastName	f	\N		\N
2dfc0885-0cfb-4153-8e8f-b984a7178241	kawtharadejoke@mail.commmm	\N	$2a$10$hAg3SR8sBkqTJwKKqrLLjeBM3.xzPx4001gWVa6V2jMjJuB11eEvG	DIAGNOSTIC_CENTRE_MANAGER	2025-07-09 14:45:30.755457+01	2025-07-09 14:45:30.755457+01	Kawthar Adejoke	t	\N		8226bc24-6a44-4fe2-9995-dae18d63624a
e4fd1195-6aac-4a60-ba60-813c119bcf03	kawtharadejoke@mail.com	\N	$2a$10$yjlsh1J.VbPtYxbvHAMTq.ayipkgNc0hXYVzatpzNwSoGx5TpUAY2	DIAGNOSTIC_CENTRE_MANAGER	2025-07-09 14:41:28.722063+01	2025-07-09 14:41:28.722063+01	Kawthar Adejoke	t	\N		8226bc24-6a44-4fe2-9995-dae18d63624a
4e055cc6-656b-4c39-b9d4-bfca092f393a	kawtharadejoke@gmail.co	\N	$2a$10$b3SVILjYq5DbA.jg4meZd.LhLX7EETUxzye3RLHhwsG1DxMWKgQbO	DIAGNOSTIC_CENTRE_MANAGER	2025-07-09 14:39:07.068386+01	2025-07-09 14:39:07.068386+01	Kawthar Adejoke	t	\N		8226bc24-6a44-4fe2-9995-dae18d63624a
ce344c07-a407-453f-8771-1f33043fa701	quduss@gmail.comm	\N	$2a$10$LdmZABUxXCuEoOmu4rD6s.5RdPp6QKHN5GZ6xAtHsGKICL5d9jAty	DIAGNOSTIC_CENTRE_MANAGER	2025-08-12 08:22:52.915205+01	2025-08-12 08:22:52.915205+01	Oyinlade Bonuola	t	\N		8226bc24-6a44-4fe2-9995-dae18d63624a
09e4bd0c-9949-4415-a27b-db04fe32e34d	kawtharadejoke@gmail.com	\N	$2a$10$z9Tp74Eb9n4Xf/rjpITx9uq6vlPuLsA6.hZOSB3XQi2v3fendA05u	DIAGNOSTIC_CENTRE_MANAGER	2025-07-09 14:34:18.369141+01	2025-07-09 14:34:18.369141+01	Kawthar Adejoke	t	\N		\N
d79c48ae-e884-4015-a99b-544d727367a5	kawtharadejoke@mail.comm	\N	$2a$10$PnKwgM1zO.M0PaQxjldFQuK9XsB4X//LdQAV2SkO2zCfN7typ9Pz.	DIAGNOSTIC_CENTRE_MANAGER	2025-07-09 14:42:43.693223+01	2025-07-09 14:42:43.693223+01	Kawthar Adejoke	t	\N		\N
0e56164b-e7d9-4f85-833f-4077e4a7afc8	qudukunl@mail.commmmmmmm	\N	$2a$10$r3QrxjWaM6Cyq34olsl2S.qqAEsABnUfFFq.bB.w6kkBUpK.CM74O	PATIENT	2025-07-05 21:37:51.489541+01	2025-07-05 21:38:25.788485+01	Boluwatife Muhsinah	t	2025-07-05 21:38:25.788485+01		\N
5ea16b88-790d-4cc0-8176-66b18cad095a	qudukunl@mail.commmmmmmmm	\N	$2a$10$9oGQjCiBFTCxCjd4Mkd44Os0d3EO.6bCsvyd.DSe1iBgLONDqDjSC	PATIENT	2025-07-06 16:39:10.744475+01	2025-07-06 16:39:10.744475+01	Boluwatife Muhsinah	f	\N		\N
61f94e76-5b10-459d-ac26-808f41bb10c2	quduskunle@gmail.com	\N	$2a$10$vCsFoCDPypv/jeUj1BKMce4XrBELZ9gW0JajooQxCXv22xW3lwmXC	PATIENT	2025-07-04 15:26:28.92308+01	2025-07-04 15:26:39.239706+01	\N	t	2025-07-04 15:26:39.239706+01		\N
53c9bb04-153c-4b81-8b5d-270e9298a037	quduskunle@gmail.comm	\N	$2a$10$zSI9v9s7o9kSdw1LJ1WRz.xq8Y7ZqzyKiaw2g1M/5pRZXFVkQwieW	PATIENT	2025-07-05 15:04:51.70956+01	2025-07-05 15:06:17.484584+01	Boluwatife Muhsinah	t	2025-07-05 15:06:17.484584+01		\N
c08f9870-d77b-443d-a25c-d75d8cdb9e91	quduskunle@gmail.commm	\N	$2a$10$Aq4GqSGFpWpes1537jCBQe3klne9j4JDKtQExQJ02Z/.4JaprTQ0C	PATIENT	2025-07-05 18:13:35.343568+01	2025-07-05 18:13:35.343568+01	Boluwatife Muhsinah	f	\N		\N
d956afd5-1a22-4f63-8a68-220bae1eb835	quduskunle@gmai.comm	\N	$2a$10$JBqtxefPHm0hi5x.aWZlu.11HvpPoTUVzRh1MJiQST52z2QW/buJi	PATIENT	2025-07-05 18:23:38.684441+01	2025-07-05 18:23:38.684441+01	Boluwatife Muhsinah	f	\N		\N
79356647-6871-4de7-868f-41343b5375c0	quduskunle@gmai.com	\N	$2a$10$D2zX6rk4xUhd1xoZTGbJvOsPkb.orD5GjPY0UW39nUxUUVgxS4zZq	PATIENT	2025-07-05 18:24:40.791121+01	2025-07-05 18:24:40.791121+01	Boluwatife Muhsinah	f	\N		\N
da746573-2d70-424e-9b63-1f868ed141db	quduskunle@gmai.co	\N	$2a$10$iMsi4EYkIsstWFkr3jcvSuX6.8WteNrySMSdbmg3Bysfx6Ni.iQ4e	PATIENT	2025-07-05 18:29:09.920281+01	2025-07-05 18:29:09.920281+01	Boluwatife Muhsinah	f	\N		\N
80c96c53-7879-4045-9a8d-ca55f474e9d1	quduskunle@gmai.commm	\N	$2a$10$4ORwwVYwlIe4503WayFdgOnPEcLixUezj8mnFtogFExC96monbNaW	PATIENT	2025-07-05 18:30:30.445862+01	2025-07-05 18:30:30.445862+01	Boluwatife Muhsinah	f	\N		\N
87ebdf03-9ec9-49c1-9520-29004f9f325c	quduskunle@gmai.commmm	\N	$2a$10$qYh48zjigdB5jITeFnrKLe8y4GzNRGSnx5pOxMuTxVQt4MLERXAeq	PATIENT	2025-07-05 18:32:06.116146+01	2025-07-05 18:32:06.116146+01	Boluwatife Muhsinah	f	\N		\N
f4eb3849-8446-40b9-a070-b0b243974f50	quduskunle@gmai.commmmm	\N	$2a$10$3jJ7MhR/3G0kr1CM4qvJou21/We8IreT9SIwuVE.EbdScG4RHwlNC	PATIENT	2025-07-05 18:32:45.819395+01	2025-07-05 18:32:45.819395+01	Boluwatife Muhsinah	f	\N		\N
5a755554-9024-46c4-a307-14d7cce84a3c	quduskunle@gmai.commmmmm	\N	$2a$10$GcyjVt2lC/fSuyiAKLgLpeSZObBOr4ud.lDXXGeogaRt937c5LwNq	PATIENT	2025-07-05 18:36:50.116526+01	2025-07-05 18:36:50.116526+01	Boluwatife Muhsinah	f	\N		\N
915102bc-a2de-40f2-8229-87e8d3ea1745	quduskunl@gmai.commmmmm	\N	$2a$10$8KWajOr70LrSoiLzqzqUd.zSWsND1dLYrPBwSv7SERT0vk0DHCAVq	PATIENT	2025-07-05 18:37:58.917322+01	2025-07-05 18:37:58.917322+01	Boluwatife Muhsinah	f	\N		\N
924462c0-fd8c-449a-ad62-e182ce9faa27	quduskunl@gmai.commmmm	\N	$2a$10$aMLV5ZXygiuwD/G2E2zyt.JuGHyTkR/3bVRCo4MlXL5tOYJ4GGUDK	PATIENT	2025-07-05 18:38:54.452932+01	2025-07-05 18:38:54.452932+01	Boluwatife Muhsinah	f	\N		\N
0bb2ffb0-9f81-4817-818b-61f41e601f43	quduskunle@mail.comm	\N	$2a$10$jBO3JRPGQn6/rePdUBWCdeXYysv0T5bUeG2Xlu/dCCq7KE8PxowhC	PATIENT	2025-07-05 20:13:11.175509+01	2025-07-05 20:13:11.175509+01	Boluwatife Muhsinah	f	\N		\N
776ebe13-a223-4caf-a2b6-c9e2d8663456	quduskunle@mail.commm	\N	$2a$10$tAA.Ll1ct.T8GoEEP61AMuwHd8BpRq5Wf2iGP4A2nHhHK/DeG90uu	PATIENT	2025-07-05 20:51:37.27112+01	2025-07-05 20:51:37.27112+01	Boluwatife Muhsinah	f	\N		\N
33c66d8b-b568-47a7-930d-7f45038dc834	quduskunle@mail.commmm	\N	$2a$10$amxTfhNceB6g6N8XOV4Lpeybjrl/7cJVal9itIvi8ROiBp0iQ7Hqi	PATIENT	2025-07-05 20:55:41.773108+01	2025-07-05 20:55:41.773108+01	Boluwatife Muhsinah	f	\N		\N
c26a95e2-1c7b-4307-be83-0643873f1a3e	qudukunle@mail.commmm	\N	$2a$10$jCAR5FuarB.3ejumQsfJ7eDN9azIsffbuaojxSQqB.KYy/nEpCUyO	PATIENT	2025-07-05 21:21:25.78428+01	2025-07-05 21:21:25.78428+01	Boluwatife Muhsinah	f	\N		\N
313e8689-5bfa-47c5-a383-1eeabae07064	qudukunle@mail.commmmm	\N	$2a$10$dsiuRp5uj/9pHBwXfa2qr.smHQD0IEeFbJPdAnRVLVLFbhhHM2VzC	PATIENT	2025-07-05 21:25:24.322063+01	2025-07-05 21:25:37.812278+01	Boluwatife Muhsinah	t	2025-07-05 21:25:37.812278+01		\N
10435c48-4ac9-49e4-928e-4f4d3d60a1ac	qudukunle@mail.commmmmmm	\N	$2a$10$O6Y6IBZivSLGZPmkX88IWufDDm5WgXjkcyHZwOlPkxzJtz2BPn9eS	PATIENT	2025-07-05 21:30:05.069168+01	2025-07-05 21:30:05.069168+01	Boluwatife Muhsinah	f	\N		\N
caf7ee13-0356-43df-b59d-dc600ffb98c9	qudukunle@mail.commmmmm	\N	$2a$10$z5PtTT96OVRH2Z0YweE49edPoseParJWwRpccL1EgNMOWzyqIvdYO	PATIENT	2025-07-05 21:29:24.336342+01	2025-07-05 21:30:25.264975+01	Boluwatife Muhsinah	t	2025-07-05 21:30:25.264975+01		\N
36b9c2b5-4a14-4057-8392-1dd260846379	qudukunle@mail.commmmmmmm	\N	$2a$10$ELepF3NI87n9.bjHxZreQujVCGzwWIip8.ImcZpEjltZkUly2p9hO	PATIENT	2025-07-05 21:32:36.46526+01	2025-07-05 21:32:36.46526+01	Boluwatife Muhsinah	f	\N		\N
e95d2438-a3b5-4d33-986d-579ef5930dce	qudukunle@m.commm	\N	$2a$10$ZoXsRNBJNVwM163nGNIHW.ILgnMjnDizyMApLtygKgtULzUbPbDjW	PATIENT	2025-07-08 17:54:34.914794+01	2025-07-08 17:54:34.914794+01	Boluwatife Muhsinah	f	\N		\N
a6c0e861-00e0-4a8d-9dea-94cc9bbdac0b	qudukunle@mail.commm	\N	$2a$10$7M4RG7AWDYW8GzcZPwVk8uNLE02HAmqHQPqqd2Jn1juTus1zZL6wa	PATIENT	2025-07-08 17:58:33.699861+01	2025-07-08 17:58:33.699861+01	Boluwatife Muhsinah	f	\N		\N
b6f6f9ba-5334-462c-a04a-04e5423c3220	qudukunle@yail.com	\N	$2a$10$lnLlONpOPifpSyMBpfyyZu9NEayElT6U8HCPGy4mxWYJhVcREbTeu	PATIENT	2025-07-08 18:13:36.164645+01	2025-07-08 18:13:36.164645+01	Boluwatife Muhsinah	f	\N		\N
aaa7e0a1-c183-4a9a-90de-c92658ae5709	qudus@yail.com	\N	$2a$10$GrdG7HSNtz0kbn5WLIItMubOoiHJj4DG6Q0fC2Kd/FNA4HsdnAHZm	PATIENT	2025-07-08 19:45:25.034068+01	2025-07-08 19:45:25.034068+01	Boluwatife Muhsinah	f	\N		\N
2b980a70-e0a4-4576-a92e-6a4d07e767d2	qudukunl@mail.commmmmmmmmm	\N	$2a$10$t9lwC1J9DxSQ8QVlBVxMw.bsUrCEVezwmgaKx5vBEc6wT4h6u9tF2	PATIENT	2025-07-06 16:39:19.960706+01	2025-07-06 16:41:25.299494+01	Boluwatife Muhsinah	t	2025-07-06 16:41:25.299494+01		\N
25308220-c7f4-40c4-a9f8-3199e457489f	qudukunle@maile.commmmmmmmmm	\N	$2a$10$jUHmkKQ9Jv2oEOAgCaTrGecHr5YmmTeESPqqR7Qiie84RLzSSMoEC	PATIENT	2025-07-06 16:45:08.470659+01	2025-07-06 16:46:51.741846+01	Boluwatife Muhsinah	t	2025-07-06 16:46:51.741846+01		\N
5837c7d0-9eec-4225-9a13-8a0a54b7a0aa	qudukunle@maile.commmmmmmmmmm	\N	$2a$10$QPcnEkszOB8Z19Tir.z05Oo4pm3zxS.o94m.zPfqdg1vQpSiMWucG	PATIENT	2025-07-06 16:44:59.932265+01	2025-07-06 16:47:02.428241+01	Boluwatife Muhsinah	t	2025-07-06 16:47:02.428241+01		\N
ea9df0b6-d6eb-4c88-a505-1b2a62e0854a	qudukunle@maile.commmmmmmmmmmm	\N	$2a$10$8qse5qRFDJop6oawmVAvsuJejbiq2oDTGWXup9muPLk52qwZCO53C	PATIENT	2025-07-06 16:44:51.898374+01	2025-07-06 16:48:41.065227+01	Boluwatife Muhsinah	t	2025-07-06 16:48:41.065227+01		\N
15d4da45-e64d-4f98-9338-5574eb21e5c9	qudukunle@mail.commmmmmmmmmmm	\N	$2a$10$eVO/YolVboiQfhdOzdHTSOa3c4xtC6.sMCzhfxnbzDHFUqZaxJ0dS	PATIENT	2025-07-06 16:44:13.492473+01	2025-07-06 16:48:50.430222+01	Boluwatife Muhsinah	t	2025-07-06 16:48:50.430222+01		\N
73fa2766-9dae-4f75-8f57-eff1d1583c38	qudukunle@mail.commmmmmmmmmm	\N	$2a$10$QclB4.RQjgpQ8mDmmESY0.js/Fds6uOTZrJF/hoV.Ipm6KoVEF1j.	PATIENT	2025-07-06 16:44:01.25621+01	2025-07-06 16:49:01.77417+01	Boluwatife Muhsinah	t	2025-07-06 16:49:01.77417+01		\N
4929b16c-c5ee-42cf-8e49-cfa78cbd4ced	qudukunle@mail.commmmmmmmmm	\N	$2a$10$0ZLjVRgPQFkzDdiVK0WKzuf3nortoCEiS14bNQKwjXQp.bT2i/nRa	PATIENT	2025-07-06 16:42:20.030291+01	2025-07-06 16:49:11.586762+01	Boluwatife Muhsinah	t	2025-07-06 16:49:11.586762+01		\N
01083ec0-578d-4ece-a5b4-97dded907e24	quduskunle@mail.com	\N	$2a$10$vrvJ81xapx0.dKRKdwd3FuiQ0Ld7/70wV9tiyQfII6p51epGVZRa.	PATIENT	2025-07-05 20:04:43.10087+01	2025-07-06 16:49:34.182312+01	Boluwatife Muhsinah	t	2025-07-06 16:49:34.182312+01		\N
916fde91-1bec-4ec7-81c5-cc4fc14b979f	quduskun@gmai.commmmmm	\N	$2a$10$3xNd52WqIOAsTd4t.dGyA.Tt.ktMHxaJnvSFpVJ5Ng5qtzeQjrOce	PATIENT	2025-07-05 19:42:37.493084+01	2025-07-06 16:49:43.73729+01	Boluwatife Muhsinah	t	2025-07-06 16:49:43.73729+01		\N
98eca9e9-1493-45e6-8b81-76074b6c65f1	qudukunle@maile.commmmmmmmm	\N	$2a$10$.Kz8Bj4fUNtdPQBT9Y08uO6v9ohlyo6pBV.bLU2XCe/Fdy4XqX8la	PATIENT	2025-07-06 16:55:30.103648+01	2025-07-06 16:55:30.103648+01	Boluwatife Muhsinah	f	\N		\N
2884b0ed-a38f-4a0d-a8bd-113bb0b6367d	qudukunle@maile.commmmmmmm	\N	$2a$10$SzJSeZaDQtcpOF6wtLIgKeTuyZsusoTM2sGElIkeyHYAK0isEcwQy	PATIENT	2025-07-06 16:55:46.219138+01	2025-07-06 16:55:46.219138+01	Boluwatife Muhsinah	f	\N		\N
a244a202-2bf1-4e55-8a2a-3e0de1fef06f	qudukunle@maile.commmmmmm	\N	$2a$10$dOY1q04.0MqpoPmm7jhst.XtvAtpfsKPydC/4WFB9SleyZYWlRfXe	PATIENT	2025-07-06 16:56:57.244363+01	2025-07-06 16:56:57.244363+01	Boluwatife Muhsinah	f	\N		\N
e15fe76e-0c78-4869-80d3-c63200e1dfd2	qudukunle@maile.commmmmm	\N	$2a$10$vVMvfiU6EWn8Gcg8h4dP/.aPY5QkowueZuU5fqyWo6LCKCWjROXHm	PATIENT	2025-07-06 16:57:49.371879+01	2025-07-06 16:57:49.371879+01	Boluwatife Muhsinah	f	\N		\N
88e1c7a5-b976-490d-b280-0b17706a4900	qudukunle@maile.commmmm	\N	$2a$10$ZvjUH5UBqm7swxJoqCrEIe1E9PhHgxaBXHO6RxNOgUAbayGq9trKK	PATIENT	2025-07-06 16:58:02.454606+01	2025-07-06 16:58:02.454606+01	Boluwatife Muhsinah	f	\N		\N
1a38846e-2de3-43fd-a659-3f2f562c117f	qudukunle@maile.commmm	\N	$2a$10$bdaFbgPQaF37ZrfziVQKyO26O5YDlu4H1UI4XEtZsB04rb0MJ5H0K	PATIENT	2025-07-06 16:59:15.88752+01	2025-07-06 16:59:15.88752+01	Boluwatife Muhsinah	f	\N		\N
55fb87d0-2851-42b7-9b1e-5ce1ed082108	qudukunle@maile.commm	\N	$2a$10$/e28ivY4rag0KFD/d3907e0SRFlvWKcMnX4Gk9Ngl55hqLQVcAi22	PATIENT	2025-07-06 17:05:06.800911+01	2025-07-06 17:05:06.800911+01	Boluwatife Muhsinah	f	\N		\N
4571b3c8-7832-45b0-9c39-1078a03c6170	quduskunlee@yail.com	\N	$2a$10$yZXxdJwPUg8qzE1ujiaCAeC2/APAC2EKP6fxUe9MJA9eqPi6kMl9C	PATIENT	2025-07-08 19:49:23.741425+01	2025-07-08 19:51:52.31316+01	Boluwatife Muhsinah	t	2025-07-08 19:51:52.31316+01		\N
97d06ef0-441d-47ab-a187-2d25b9dda070	quduskunleee@yail.com	\N	$2a$10$YhFeNH3rta6ISw5SYu/aYueOvg7VwqqPAysAEmyOcS8VxlAsMnt6O	PATIENT	2025-07-08 19:58:06.931152+01	2025-07-08 19:58:06.931152+01	Boluwatife Muhsinah	f	\N		\N
fc6e092a-d740-43fc-9209-54ed05af3c6e	quduskunleeee@yail.com	\N	$2a$10$AoUWFFbzsioWb.0EIF6VueFdvuI4eemfpK6VqWjI6fOyjMEv7XGo2	PATIENT	2025-07-08 20:05:21.99986+01	2025-07-08 20:05:21.99986+01	Boluwatife Muhsinah	f	\N		\N
463faa4a-426c-47e8-8e88-156f408dc1c7	quduskunleeeee@yail.com	\N	$2a$10$ErrK7/S2jWvEnYdDfim/J.BPsIThai1Ajkf7LFqytDFBjNV8M/Csy	PATIENT	2025-07-08 20:06:07.931318+01	2025-07-08 20:06:27.341527+01	Boluwatife Muhsinah	t	2025-07-08 20:06:27.341527+01		\N
7db9bad9-e3a3-4a38-8711-0201e27fde84	quduskunleeeee@yail.comm	\N	$2a$10$yjqKuSEFSlVDJ9QpI7jEAuW9.M4xTAzsBdVGFURxY9yeA6n7x3Dh6	PATIENT	2025-07-08 21:06:50.880575+01	2025-07-08 21:11:44.73622+01	Boluwatife Muhsinah	t	2025-07-08 21:11:44.73622+01		\N
e114862b-19ed-4214-bfab-a696d2b668a4	quduskunleeeeee@yail.comm	\N	$2a$10$.LjSNo5C8VsXgLTHXaOGKOA0iZO4vzAGCUVc.E7wxV0MxtalLfxBy	PATIENT	2025-07-08 21:20:00.566231+01	2025-07-08 21:20:00.566231+01	Boluwatife Muhsinah	f	\N		\N
82916942-5406-45ab-aaa8-f6be02c43de5	quduskunleeeeeee@yail.comm	\N	$2a$10$RJOsbifgS3sWfxzq.YO43uSRUIMrB/33v88VGqYk3uSBNbbOle5FW	PATIENT	2025-07-08 21:20:08.27551+01	2025-07-08 21:20:08.27551+01	Boluwatife Muhsinah	f	\N		\N
46ec9425-c2f4-4ced-9e99-7bf142e1a467	quduskunleeeeeee@yaill.comm	\N	$2a$10$6hXHp9qZL3VgY/b9rnkG7u8MVyL55yWsUteUZ6AMh3s4gMpeCeoSe	PATIENT	2025-07-08 21:20:50.965872+01	2025-07-08 21:20:50.965872+01	Boluwatife Muhsinah	f	\N		\N
39ae92a0-9e6a-438b-8db2-6a71d4eb99b1	qudusk@yaill.comm	\N	$2a$10$fKp1Xw.5NeKWXjD7cuYMfuRRABFejZC9SWNkIt0qarJKJUtm/lRZe	PATIENT	2025-07-17 15:35:06.550239+01	2025-07-17 15:35:06.550239+01	Boluwatife Muhsinah	f	\N		\N
ffdd3626-712c-45e6-8823-07650be3ecaa	abdul-quddus.yekeen@diagnoxix.com	\N	$2a$10$7GEwQYHNbYr7Md1.Vv8rZuHzt63oBaln9Hoi5qlon5HaJqoqc7W36	PATIENT	2025-07-17 17:15:43.454057+01	2025-07-17 17:38:20.776265+01	Boluwatife Muhsinah	t	2025-07-17 17:38:20.776265+01		\N
b1d0bc11-e91b-4fbb-8c8a-1f4cf2e31d23	assets@diagnoxix.com	\N	$2a$10$Qa61IZntqJJJa2XbjgTHyOCF9n9vJxISlN/DrrjSayFt5Qa1twAqO	PATIENT	2025-12-03 15:02:10.112383+01	2025-12-03 15:02:10.112383+01	Abdul-Quddus Yekeen	f	\N		\N
\.


--
-- Name: appointments appointments_pkey; Type: CONSTRAINT; Schema: public; Owner: abumuhsinah
--

ALTER TABLE ONLY public.appointments
    ADD CONSTRAINT appointments_pkey PRIMARY KEY (id);


--
-- Name: diagnostic_centre_availability diagnostic_centre_availabilit_diagnostic_centre_id_day_of_w_key; Type: CONSTRAINT; Schema: public; Owner: abumuhsinah
--

ALTER TABLE ONLY public.diagnostic_centre_availability
    ADD CONSTRAINT diagnostic_centre_availabilit_diagnostic_centre_id_day_of_w_key UNIQUE (diagnostic_centre_id, day_of_week);


--
-- Name: diagnostic_centre_availability diagnostic_centre_availability_pkey; Type: CONSTRAINT; Schema: public; Owner: abumuhsinah
--

ALTER TABLE ONLY public.diagnostic_centre_availability
    ADD CONSTRAINT diagnostic_centre_availability_pkey PRIMARY KEY (id);


--
-- Name: diagnostic_centre_test_prices diagnostic_centre_test_prices_diagnostic_centre_id_test_typ_key; Type: CONSTRAINT; Schema: public; Owner: abumuhsinah
--

ALTER TABLE ONLY public.diagnostic_centre_test_prices
    ADD CONSTRAINT diagnostic_centre_test_prices_diagnostic_centre_id_test_typ_key UNIQUE (diagnostic_centre_id, test_type);


--
-- Name: diagnostic_centre_test_prices diagnostic_centre_test_prices_pkey; Type: CONSTRAINT; Schema: public; Owner: abumuhsinah
--

ALTER TABLE ONLY public.diagnostic_centre_test_prices
    ADD CONSTRAINT diagnostic_centre_test_prices_pkey PRIMARY KEY (id);


--
-- Name: diagnostic_centres diagnostic_centres_diagnostic_centre_name_created_by_longit_key; Type: CONSTRAINT; Schema: public; Owner: abumuhsinah
--

ALTER TABLE ONLY public.diagnostic_centres
    ADD CONSTRAINT diagnostic_centres_diagnostic_centre_name_created_by_longit_key UNIQUE (diagnostic_centre_name, created_by, longitude, latitude, address);


--
-- Name: diagnostic_centres diagnostic_centres_latitude_longitude_key; Type: CONSTRAINT; Schema: public; Owner: abumuhsinah
--

ALTER TABLE ONLY public.diagnostic_centres
    ADD CONSTRAINT diagnostic_centres_latitude_longitude_key UNIQUE (latitude, longitude);


--
-- Name: diagnostic_centres diagnostic_centres_pkey; Type: CONSTRAINT; Schema: public; Owner: abumuhsinah
--

ALTER TABLE ONLY public.diagnostic_centres
    ADD CONSTRAINT diagnostic_centres_pkey PRIMARY KEY (id);


--
-- Name: diagnostic_schedules diagnostic_schedules_pkey; Type: CONSTRAINT; Schema: public; Owner: abumuhsinah
--

ALTER TABLE ONLY public.diagnostic_schedules
    ADD CONSTRAINT diagnostic_schedules_pkey PRIMARY KEY (id);


--
-- Name: diagnostic_schedules diagnostic_schedules_user_id_diagnostic_centre_id_test_type_key; Type: CONSTRAINT; Schema: public; Owner: abumuhsinah
--

ALTER TABLE ONLY public.diagnostic_schedules
    ADD CONSTRAINT diagnostic_schedules_user_id_diagnostic_centre_id_test_type_key UNIQUE (user_id, diagnostic_centre_id, test_type, schedule_time);


--
-- Name: email_verification_tokens email_verification_tokens_pkey; Type: CONSTRAINT; Schema: public; Owner: abumuhsinah
--

ALTER TABLE ONLY public.email_verification_tokens
    ADD CONSTRAINT email_verification_tokens_pkey PRIMARY KEY (id);


--
-- Name: medical_records medical_records_pkey; Type: CONSTRAINT; Schema: public; Owner: abumuhsinah
--

ALTER TABLE ONLY public.medical_records
    ADD CONSTRAINT medical_records_pkey PRIMARY KEY (id);


--
-- Name: notifications notifications_pkey; Type: CONSTRAINT; Schema: public; Owner: abumuhsinah
--

ALTER TABLE ONLY public.notifications
    ADD CONSTRAINT notifications_pkey PRIMARY KEY (id);


--
-- Name: password_reset_tokens password_reset_tokens_pkey; Type: CONSTRAINT; Schema: public; Owner: abumuhsinah
--

ALTER TABLE ONLY public.password_reset_tokens
    ADD CONSTRAINT password_reset_tokens_pkey PRIMARY KEY (id);


--
-- Name: password_reset_tokens password_reset_tokens_token_key; Type: CONSTRAINT; Schema: public; Owner: abumuhsinah
--

ALTER TABLE ONLY public.password_reset_tokens
    ADD CONSTRAINT password_reset_tokens_token_key UNIQUE (token);


--
-- Name: payments payments_pkey; Type: CONSTRAINT; Schema: public; Owner: abumuhsinah
--

ALTER TABLE ONLY public.payments
    ADD CONSTRAINT payments_pkey PRIMARY KEY (id);


--
-- Name: schema_migrations schema_migrations_pkey; Type: CONSTRAINT; Schema: public; Owner: abumuhsinah
--

ALTER TABLE ONLY public.schema_migrations
    ADD CONSTRAINT schema_migrations_pkey PRIMARY KEY (version);


--
-- Name: diagnostic_centres unique_admin_id; Type: CONSTRAINT; Schema: public; Owner: abumuhsinah
--

ALTER TABLE ONLY public.diagnostic_centres
    ADD CONSTRAINT unique_admin_id UNIQUE (admin_id);


--
-- Name: users users_email_key; Type: CONSTRAINT; Schema: public; Owner: abumuhsinah
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_email_key UNIQUE (email);


--
-- Name: users users_pkey; Type: CONSTRAINT; Schema: public; Owner: abumuhsinah
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_pkey PRIMARY KEY (id);


--
-- Name: idx_appointments_centre; Type: INDEX; Schema: public; Owner: abumuhsinah
--

CREATE INDEX idx_appointments_centre ON public.appointments USING btree (diagnostic_centre_id);


--
-- Name: idx_appointments_created; Type: INDEX; Schema: public; Owner: abumuhsinah
--

CREATE INDEX idx_appointments_created ON public.appointments USING btree (created_at DESC);


--
-- Name: idx_appointments_date; Type: INDEX; Schema: public; Owner: abumuhsinah
--

CREATE INDEX idx_appointments_date ON public.appointments USING btree (appointment_date);


--
-- Name: idx_appointments_patient; Type: INDEX; Schema: public; Owner: abumuhsinah
--

CREATE INDEX idx_appointments_patient ON public.appointments USING btree (patient_id);


--
-- Name: idx_appointments_payment_status; Type: INDEX; Schema: public; Owner: abumuhsinah
--

CREATE INDEX idx_appointments_payment_status ON public.appointments USING btree (payment_status);


--
-- Name: idx_appointments_reminder; Type: INDEX; Schema: public; Owner: abumuhsinah
--

CREATE INDEX idx_appointments_reminder ON public.appointments USING btree (reminder_sent, appointment_date) WHERE ((status = 'confirmed'::public.appointment_status) AND (reminder_sent = false));


--
-- Name: idx_appointments_schedule; Type: INDEX; Schema: public; Owner: abumuhsinah
--

CREATE INDEX idx_appointments_schedule ON public.appointments USING btree (schedule_id);


--
-- Name: idx_appointments_status; Type: INDEX; Schema: public; Owner: abumuhsinah
--

CREATE INDEX idx_appointments_status ON public.appointments USING btree (status);


--
-- Name: idx_diagnostic_centre_availability_centre; Type: INDEX; Schema: public; Owner: abumuhsinah
--

CREATE INDEX idx_diagnostic_centre_availability_centre ON public.diagnostic_centre_availability USING btree (diagnostic_centre_id);


--
-- Name: idx_diagnostic_centre_availability_day_time; Type: INDEX; Schema: public; Owner: abumuhsinah
--

CREATE INDEX idx_diagnostic_centre_availability_day_time ON public.diagnostic_centre_availability USING btree (day_of_week, start_time, end_time);


--
-- Name: idx_diagnostic_schedules_centre_status_time; Type: INDEX; Schema: public; Owner: abumuhsinah
--

CREATE INDEX idx_diagnostic_schedules_centre_status_time ON public.diagnostic_schedules USING btree (diagnostic_centre_id, schedule_status, schedule_time DESC);


--
-- Name: idx_diagnostic_schedules_id_centre_user; Type: INDEX; Schema: public; Owner: abumuhsinah
--

CREATE INDEX idx_diagnostic_schedules_id_centre_user ON public.diagnostic_schedules USING btree (id, diagnostic_centre_id, user_id);


--
-- Name: idx_diagnostic_schedules_id_user_id; Type: INDEX; Schema: public; Owner: abumuhsinah
--

CREATE INDEX idx_diagnostic_schedules_id_user_id ON public.diagnostic_schedules USING btree (id, user_id);


--
-- Name: idx_diagnostic_schedules_status; Type: INDEX; Schema: public; Owner: abumuhsinah
--

CREATE INDEX idx_diagnostic_schedules_status ON public.diagnostic_schedules USING btree (schedule_status);


--
-- Name: idx_email_verification_tokens_email; Type: INDEX; Schema: public; Owner: abumuhsinah
--

CREATE INDEX idx_email_verification_tokens_email ON public.email_verification_tokens USING btree (email);


--
-- Name: idx_email_verification_tokens_token; Type: INDEX; Schema: public; Owner: abumuhsinah
--

CREATE INDEX idx_email_verification_tokens_token ON public.email_verification_tokens USING btree (token);


--
-- Name: idx_medical_records_uploader_id; Type: INDEX; Schema: public; Owner: abumuhsinah
--

CREATE INDEX idx_medical_records_uploader_id ON public.medical_records USING btree (uploader_id);


--
-- Name: idx_medical_records_uploader_id_created_at; Type: INDEX; Schema: public; Owner: abumuhsinah
--

CREATE INDEX idx_medical_records_uploader_id_created_at ON public.medical_records USING btree (uploader_id, created_at DESC);


--
-- Name: idx_medical_records_user_id; Type: INDEX; Schema: public; Owner: abumuhsinah
--

CREATE INDEX idx_medical_records_user_id ON public.medical_records USING btree (user_id);


--
-- Name: idx_medical_records_user_id_created_at; Type: INDEX; Schema: public; Owner: abumuhsinah
--

CREATE INDEX idx_medical_records_user_id_created_at ON public.medical_records USING btree (user_id, created_at DESC);


--
-- Name: idx_notifications_created_at; Type: INDEX; Schema: public; Owner: abumuhsinah
--

CREATE INDEX idx_notifications_created_at ON public.notifications USING btree (created_at);


--
-- Name: idx_notifications_read; Type: INDEX; Schema: public; Owner: abumuhsinah
--

CREATE INDEX idx_notifications_read ON public.notifications USING btree (read);


--
-- Name: idx_notifications_user_id; Type: INDEX; Schema: public; Owner: abumuhsinah
--

CREATE INDEX idx_notifications_user_id ON public.notifications USING btree (user_id);


--
-- Name: idx_payments_appointment; Type: INDEX; Schema: public; Owner: abumuhsinah
--

CREATE INDEX idx_payments_appointment ON public.payments USING btree (appointment_id);


--
-- Name: idx_payments_centre; Type: INDEX; Schema: public; Owner: abumuhsinah
--

CREATE INDEX idx_payments_centre ON public.payments USING btree (diagnostic_centre_id);


--
-- Name: idx_payments_created; Type: INDEX; Schema: public; Owner: abumuhsinah
--

CREATE INDEX idx_payments_created ON public.payments USING btree (created_at DESC);


--
-- Name: idx_payments_date; Type: INDEX; Schema: public; Owner: abumuhsinah
--

CREATE INDEX idx_payments_date ON public.payments USING btree (payment_date DESC NULLS LAST);


--
-- Name: idx_payments_patient; Type: INDEX; Schema: public; Owner: abumuhsinah
--

CREATE INDEX idx_payments_patient ON public.payments USING btree (patient_id);


--
-- Name: idx_payments_status; Type: INDEX; Schema: public; Owner: abumuhsinah
--

CREATE INDEX idx_payments_status ON public.payments USING btree (payment_status);


--
-- Name: idx_users_phone; Type: INDEX; Schema: public; Owner: abumuhsinah
--

CREATE INDEX idx_users_phone ON public.users USING btree (phone_number);


--
-- Name: diagnostic_schedules check_slot_availability_trigger; Type: TRIGGER; Schema: public; Owner: abumuhsinah
--

CREATE TRIGGER check_slot_availability_trigger BEFORE INSERT OR UPDATE OF schedule_time ON public.diagnostic_schedules FOR EACH ROW EXECUTE FUNCTION public.check_slot_availability();


--
-- Name: diagnostic_centres track_admin_changes; Type: TRIGGER; Schema: public; Owner: abumuhsinah
--

CREATE TRIGGER track_admin_changes BEFORE UPDATE ON public.diagnostic_centres FOR EACH ROW EXECUTE FUNCTION public.track_admin_changes();


--
-- Name: medical_records trg_validate_uploader_id; Type: TRIGGER; Schema: public; Owner: abumuhsinah
--

CREATE TRIGGER trg_validate_uploader_id BEFORE INSERT OR UPDATE ON public.medical_records FOR EACH ROW EXECUTE FUNCTION public.validate_uploader_id();


--
-- Name: appointments update_appointment_timestamp; Type: TRIGGER; Schema: public; Owner: abumuhsinah
--

CREATE TRIGGER update_appointment_timestamp BEFORE UPDATE ON public.appointments FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();


--
-- Name: diagnostic_centre_availability update_diagnostic_centre_availability_updated_at; Type: TRIGGER; Schema: public; Owner: abumuhsinah
--

CREATE TRIGGER update_diagnostic_centre_availability_updated_at BEFORE UPDATE ON public.diagnostic_centre_availability FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();


--
-- Name: payments update_payment_timestamp; Type: TRIGGER; Schema: public; Owner: abumuhsinah
--

CREATE TRIGGER update_payment_timestamp BEFORE UPDATE ON public.payments FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();


--
-- Name: appointments validate_appointment; Type: TRIGGER; Schema: public; Owner: abumuhsinah
--

CREATE TRIGGER validate_appointment BEFORE INSERT OR UPDATE ON public.appointments FOR EACH ROW EXECUTE FUNCTION public.validate_appointment_time_slot();


--
-- Name: appointments appointments_cancelled_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: abumuhsinah
--

ALTER TABLE ONLY public.appointments
    ADD CONSTRAINT appointments_cancelled_by_fkey FOREIGN KEY (cancelled_by) REFERENCES public.users(id);


--
-- Name: appointments appointments_diagnostic_centre_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: abumuhsinah
--

ALTER TABLE ONLY public.appointments
    ADD CONSTRAINT appointments_diagnostic_centre_id_fkey FOREIGN KEY (diagnostic_centre_id) REFERENCES public.diagnostic_centres(id);


--
-- Name: appointments appointments_original_appointment_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: abumuhsinah
--

ALTER TABLE ONLY public.appointments
    ADD CONSTRAINT appointments_original_appointment_id_fkey FOREIGN KEY (original_appointment_id) REFERENCES public.appointments(id);


--
-- Name: appointments appointments_patient_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: abumuhsinah
--

ALTER TABLE ONLY public.appointments
    ADD CONSTRAINT appointments_patient_id_fkey FOREIGN KEY (patient_id) REFERENCES public.users(id);


--
-- Name: appointments appointments_rescheduled_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: abumuhsinah
--

ALTER TABLE ONLY public.appointments
    ADD CONSTRAINT appointments_rescheduled_by_fkey FOREIGN KEY (rescheduled_by) REFERENCES public.users(id);


--
-- Name: diagnostic_centre_availability diagnostic_centre_availability_diagnostic_centre_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: abumuhsinah
--

ALTER TABLE ONLY public.diagnostic_centre_availability
    ADD CONSTRAINT diagnostic_centre_availability_diagnostic_centre_id_fkey FOREIGN KEY (diagnostic_centre_id) REFERENCES public.diagnostic_centres(id) ON DELETE CASCADE;


--
-- Name: diagnostic_centre_test_prices diagnostic_centre_test_prices_diagnostic_centre_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: abumuhsinah
--

ALTER TABLE ONLY public.diagnostic_centre_test_prices
    ADD CONSTRAINT diagnostic_centre_test_prices_diagnostic_centre_id_fkey FOREIGN KEY (diagnostic_centre_id) REFERENCES public.diagnostic_centres(id) ON DELETE CASCADE;


--
-- Name: diagnostic_centres diagnostic_centres_admin_assigned_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: abumuhsinah
--

ALTER TABLE ONLY public.diagnostic_centres
    ADD CONSTRAINT diagnostic_centres_admin_assigned_by_fkey FOREIGN KEY (admin_assigned_by) REFERENCES public.users(id);


--
-- Name: diagnostic_centres diagnostic_centres_admin_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: abumuhsinah
--

ALTER TABLE ONLY public.diagnostic_centres
    ADD CONSTRAINT diagnostic_centres_admin_id_fkey FOREIGN KEY (admin_id) REFERENCES public.users(id);


--
-- Name: diagnostic_centres diagnostic_centres_admin_unassigned_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: abumuhsinah
--

ALTER TABLE ONLY public.diagnostic_centres
    ADD CONSTRAINT diagnostic_centres_admin_unassigned_by_fkey FOREIGN KEY (admin_unassigned_by) REFERENCES public.users(id);


--
-- Name: diagnostic_centres diagnostic_centres_created_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: abumuhsinah
--

ALTER TABLE ONLY public.diagnostic_centres
    ADD CONSTRAINT diagnostic_centres_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.users(id);


--
-- Name: diagnostic_schedules diagnostic_schedules_diagnostic_centre_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: abumuhsinah
--

ALTER TABLE ONLY public.diagnostic_schedules
    ADD CONSTRAINT diagnostic_schedules_diagnostic_centre_id_fkey FOREIGN KEY (diagnostic_centre_id) REFERENCES public.diagnostic_centres(id);


--
-- Name: diagnostic_schedules diagnostic_schedules_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: abumuhsinah
--

ALTER TABLE ONLY public.diagnostic_schedules
    ADD CONSTRAINT diagnostic_schedules_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id);


--
-- Name: email_verification_tokens email_verification_tokens_email_fkey; Type: FK CONSTRAINT; Schema: public; Owner: abumuhsinah
--

ALTER TABLE ONLY public.email_verification_tokens
    ADD CONSTRAINT email_verification_tokens_email_fkey FOREIGN KEY (email) REFERENCES public.users(email) ON DELETE CASCADE;


--
-- Name: users fk_created_admin; Type: FK CONSTRAINT; Schema: public; Owner: abumuhsinah
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT fk_created_admin FOREIGN KEY (created_admin) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: notifications fk_user; Type: FK CONSTRAINT; Schema: public; Owner: abumuhsinah
--

ALTER TABLE ONLY public.notifications
    ADD CONSTRAINT fk_user FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: medical_records medical_records_uploader_admin_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: abumuhsinah
--

ALTER TABLE ONLY public.medical_records
    ADD CONSTRAINT medical_records_uploader_admin_id_fkey FOREIGN KEY (uploader_admin_id) REFERENCES public.users(id);


--
-- Name: medical_records medical_records_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: abumuhsinah
--

ALTER TABLE ONLY public.medical_records
    ADD CONSTRAINT medical_records_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id);


--
-- Name: notifications notifications_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: abumuhsinah
--

ALTER TABLE ONLY public.notifications
    ADD CONSTRAINT notifications_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id);


--
-- Name: payments payments_appointment_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: abumuhsinah
--

ALTER TABLE ONLY public.payments
    ADD CONSTRAINT payments_appointment_id_fkey FOREIGN KEY (appointment_id) REFERENCES public.appointments(id);


--
-- Name: payments payments_diagnostic_centre_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: abumuhsinah
--

ALTER TABLE ONLY public.payments
    ADD CONSTRAINT payments_diagnostic_centre_id_fkey FOREIGN KEY (diagnostic_centre_id) REFERENCES public.diagnostic_centres(id);


--
-- Name: payments payments_patient_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: abumuhsinah
--

ALTER TABLE ONLY public.payments
    ADD CONSTRAINT payments_patient_id_fkey FOREIGN KEY (patient_id) REFERENCES public.users(id);


--
-- Name: payments payments_refunded_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: abumuhsinah
--

ALTER TABLE ONLY public.payments
    ADD CONSTRAINT payments_refunded_by_fkey FOREIGN KEY (refunded_by) REFERENCES public.users(id);


--
-- PostgreSQL database dump complete
--

\unrestrict kUbgZJQXdBGtwHfVw3fcHKuQQI73y98ozVhh8IzS2IgYcdwNqumjjgqjkX2N0I7

