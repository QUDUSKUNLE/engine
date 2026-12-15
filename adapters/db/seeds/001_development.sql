-- Development/test fixtures only. Apply migrations first:
-- psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f adapters/db/seeds/001_development.sql
-- All seeded accounts use the password: SeedPass123!
-- Do not run this script against production or shared environments.
-- Seed counts: 50 users, 25 diagnostic centres, 50 availability rows, 50 prices.

BEGIN;

INSERT INTO users (
    id,
    email,
    password,
    user_type,
    fullname,
    phone_number,
    email_verified,
    email_verified_at
) VALUES (
    '00000000-0000-4000-8000-000000000001',
    'seed.owner@example.test',
    '$2a$10$ovrIm6hHUO3dz2zPFhDfyuLf9hc1y4Or/93Mp4/FxJr18mAKj30se',
    'DIAGNOSTIC_CENTRE_OWNER',
    'Seed Centre Owner',
    '+2348000000001',
    TRUE,
    NOW()
)
ON CONFLICT (id) DO UPDATE SET
    email = EXCLUDED.email,
    password = EXCLUDED.password,
    user_type = EXCLUDED.user_type,
    fullname = EXCLUDED.fullname,
    phone_number = EXCLUDED.phone_number,
    email_verified = EXCLUDED.email_verified,
    email_verified_at = EXCLUDED.email_verified_at,
    updated_at = NOW();

INSERT INTO users (
    id,
    email,
    password,
    user_type,
    fullname,
    phone_number,
    email_verified,
    email_verified_at,
    created_admin
) VALUES
(
    '00000000-0000-4000-8000-000000000002',
    'seed.manager@example.test',
    '$2a$10$ovrIm6hHUO3dz2zPFhDfyuLf9hc1y4Or/93Mp4/FxJr18mAKj30se',
    'DIAGNOSTIC_CENTRE_MANAGER',
    'Seed Centre Manager',
    '+2348000000002',
    TRUE,
    NOW(),
    '00000000-0000-4000-8000-000000000001'
),
(
    '00000000-0000-4000-8000-000000000003',
    'seed.patient@example.test',
    '$2a$10$ovrIm6hHUO3dz2zPFhDfyuLf9hc1y4Or/93Mp4/FxJr18mAKj30se',
    'PATIENT',
    'Seed Patient',
    '+2348000000003',
    TRUE,
    NOW(),
    '00000000-0000-4000-8000-000000000001'
)
ON CONFLICT (id) DO UPDATE SET
    email = EXCLUDED.email,
    password = EXCLUDED.password,
    user_type = EXCLUDED.user_type,
    fullname = EXCLUDED.fullname,
    phone_number = EXCLUDED.phone_number,
    email_verified = EXCLUDED.email_verified,
    email_verified_at = EXCLUDED.email_verified_at,
    created_admin = EXCLUDED.created_admin,
    updated_at = NOW();

INSERT INTO users (
    id,
    email,
    password,
    user_type,
    fullname,
    phone_number,
    email_verified,
    email_verified_at,
    created_admin
)
SELECT
    ('00000000-0000-4000-8000-' || lpad(user_number::text, 12, '0'))::uuid,
    'seed.manager.' || lpad(user_number::text, 2, '0') || '@example.test',
    '$2a$10$ovrIm6hHUO3dz2zPFhDfyuLf9hc1y4Or/93Mp4/FxJr18mAKj30se',
    'DIAGNOSTIC_CENTRE_MANAGER',
    'Seed Centre Manager ' || lpad(user_number::text, 2, '0'),
    '+234800' || lpad(user_number::text, 7, '0'),
    TRUE,
    NOW(),
    '00000000-0000-4000-8000-000000000001'
FROM generate_series(4, 27) AS numbers(user_number)
ON CONFLICT (id) DO UPDATE SET
    email = EXCLUDED.email,
    password = EXCLUDED.password,
    user_type = EXCLUDED.user_type,
    fullname = EXCLUDED.fullname,
    phone_number = EXCLUDED.phone_number,
    email_verified = EXCLUDED.email_verified,
    email_verified_at = EXCLUDED.email_verified_at,
    created_admin = EXCLUDED.created_admin,
    updated_at = NOW();

INSERT INTO users (
    id,
    email,
    password,
    user_type,
    fullname,
    phone_number,
    email_verified,
    email_verified_at,
    created_admin
)
SELECT
    ('00000000-0000-4000-8000-' || lpad(user_number::text, 12, '0'))::uuid,
    'seed.patient.' || lpad(user_number::text, 2, '0') || '@example.test',
    '$2a$10$ovrIm6hHUO3dz2zPFhDfyuLf9hc1y4Or/93Mp4/FxJr18mAKj30se',
    'PATIENT',
    'Seed Patient ' || lpad(user_number::text, 2, '0'),
    '+234800' || lpad(user_number::text, 7, '0'),
    TRUE,
    NOW(),
    '00000000-0000-4000-8000-000000000001'
FROM generate_series(28, 50) AS numbers(user_number)
ON CONFLICT (id) DO UPDATE SET
    email = EXCLUDED.email,
    password = EXCLUDED.password,
    user_type = EXCLUDED.user_type,
    fullname = EXCLUDED.fullname,
    phone_number = EXCLUDED.phone_number,
    email_verified = EXCLUDED.email_verified,
    email_verified_at = EXCLUDED.email_verified_at,
    created_admin = EXCLUDED.created_admin,
    updated_at = NOW();

INSERT INTO diagnostic_centres (
    id,
    diagnostic_centre_name,
    latitude,
    longitude,
    address,
    contact,
    doctors,
    available_tests,
    created_by,
    admin_id,
    admin_assigned_at,
    admin_assigned_by,
    admin_status
)
SELECT
    ('00000000-0000-4000-8000-' || lpad((100 + centre_number)::text, 12, '0'))::uuid,
    CASE
        WHEN centre_number = 1 THEN 'Seed Diagnostic Centre'
        ELSE 'Seed Diagnostic Centre ' || lpad(centre_number::text, 2, '0')
    END,
    9.0765 + ((centre_number - 1) * 0.001),
    7.3986 + ((centre_number - 1) * 0.001),
    jsonb_build_object(
        'street', 'Example Road ' || centre_number,
        'city', 'Abuja',
        'state', 'FCT',
        'country', 'Nigeria'
    ),
    jsonb_build_object(
        'phone', '+234800' || lpad((100 + centre_number)::text, 7, '0'),
        'email', 'centre.' || lpad(centre_number::text, 2, '0') || '@example.test'
    ),
    ARRAY['Male', 'Female'],
    ARRAY['COMPLETE_BLOOD_COUNT', 'LIPID_PROFILE', 'ULTRASOUND', 'X_RAY'],
    '00000000-0000-4000-8000-000000000002'::uuid,
    (
        '00000000-0000-4000-8000-' ||
        lpad(CASE WHEN centre_number = 1 THEN 2 ELSE centre_number + 2 END::text, 12, '0')
    )::uuid,
    NOW(),
    (
        '00000000-0000-4000-8000-' ||
        lpad(CASE WHEN centre_number = 1 THEN 1 ELSE centre_number + 2 END::text, 12, '0')
    )::uuid,
    'ASSIGNED'
FROM generate_series(1, 25) AS centres(centre_number)
ON CONFLICT (id) DO UPDATE SET
    diagnostic_centre_name = EXCLUDED.diagnostic_centre_name,
    latitude = EXCLUDED.latitude,
    longitude = EXCLUDED.longitude,
    address = EXCLUDED.address,
    contact = EXCLUDED.contact,
    doctors = EXCLUDED.doctors,
    available_tests = EXCLUDED.available_tests,
    created_by = EXCLUDED.created_by,
    admin_id = EXCLUDED.admin_id,
    admin_assigned_at = EXCLUDED.admin_assigned_at,
    admin_assigned_by = EXCLUDED.admin_assigned_by,
    admin_status = EXCLUDED.admin_status,
    updated_at = NOW();

INSERT INTO diagnostic_centre_availability (
    diagnostic_centre_id,
    day_of_week,
    start_time,
    end_time,
    max_appointments,
    slot_duration,
    break_time
)
SELECT
    ('00000000-0000-4000-8000-' || lpad((100 + centre_number)::text, 12, '0'))::uuid,
    availability.day_of_week,
    '08:00',
    '17:00',
    12,
    30,
    5
FROM generate_series(1, 25) AS centres(centre_number)
CROSS JOIN (VALUES ('monday'), ('wednesday')) AS availability(day_of_week)
ON CONFLICT (diagnostic_centre_id, day_of_week) DO UPDATE SET
    start_time = EXCLUDED.start_time,
    end_time = EXCLUDED.end_time,
    max_appointments = EXCLUDED.max_appointments,
    slot_duration = EXCLUDED.slot_duration,
    break_time = EXCLUDED.break_time,
    updated_at = NOW();

INSERT INTO diagnostic_centre_test_prices (
    diagnostic_centre_id,
    test_type,
    price,
    currency,
    is_active
)
SELECT
    ('00000000-0000-4000-8000-' || lpad((100 + centre_number)::text, 12, '0'))::uuid,
    prices.test_type,
    prices.price + ((centre_number - 1) * 100),
    'NGN',
    TRUE
FROM generate_series(1, 25) AS centres(centre_number)
CROSS JOIN (
    VALUES
        ('COMPLETE_BLOOD_COUNT', 7500.00::numeric),
        ('LIPID_PROFILE', 9500.00::numeric)
) AS prices(test_type, price)
ON CONFLICT (diagnostic_centre_id, test_type) DO UPDATE SET
    price = EXCLUDED.price,
    currency = EXCLUDED.currency,
    is_active = EXCLUDED.is_active,
    updated_at = NOW();

COMMIT;
