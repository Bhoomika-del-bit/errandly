-- Categories with their own form fields, and runner trust tiers.
-- Written to upgrade a database that already ran 001 and 002.

-- Trust tiers: 0 = basic (phone verified), 1 = ID verified, 2 = background verified.
ALTER TABLE users
    ADD COLUMN trust_tier SMALLINT NOT NULL DEFAULT 0 CHECK (trust_tier BETWEEN 0 AND 2),
    ADD COLUMN gender TEXT CHECK (gender IN ('female', 'male', 'other'));

CREATE TABLE categories (
    slug           TEXT PRIMARY KEY,
    name           TEXT NOT NULL,
    description    TEXT NOT NULL,
    min_trust_tier SMALLINT NOT NULL DEFAULT 0 CHECK (min_trust_tier BETWEEN 0 AND 2),
    proof_type     TEXT NOT NULL CHECK (proof_type IN ('photo', 'receipt', 'video')),
    fields         JSONB NOT NULL DEFAULT '[]',  -- the category's own form, as data
    sort_order     SMALLINT NOT NULL DEFAULT 0
);

INSERT INTO categories (slug, name, description, min_trust_tier, proof_type, sort_order, fields) VALUES
('elder_assist', 'Elder assistance',
 'Meet parents at the airport or station, go with them to a hospital visit, or check in on them at home.',
 2, 'photo', 1, $$[
  {"key":"person_name","label":"Who will the runner meet?","type":"text","required":true},
  {"key":"meeting_point","label":"Meeting point","type":"select","required":true,
   "options":["Airport arrivals","Railway station platform","Bus stand","Their home","Hospital"]},
  {"key":"journey_ref","label":"Flight or train number","type":"text","help":"For example 6E 512"},
  {"key":"meet_at","label":"Arrival or meeting time","type":"datetime","required":true},
  {"key":"mobility","label":"Mobility needs","type":"select","required":true,
   "options":["None","Walking stick","Needs an arm to lean on","Wheelchair"]},
  {"key":"emergency_contact","label":"Emergency contact number","type":"phone","required":true},
  {"key":"languages","label":"Languages they speak","type":"text"}
 ]$$),
('government', 'Government office help',
 'Submit or collect documents where a representative is allowed, hold a queue token, or find out what an office needs.',
 1, 'receipt', 2, $$[
  {"key":"office","label":"Office name and branch","type":"text","required":true,"help":"For example BMTC pass counter, Shantinagar"},
  {"key":"work","label":"What should the runner do?","type":"select","required":true,
   "options":["Submit documents","Collect documents","Get a queue token","Find out what is needed"]},
  {"key":"documents","label":"Documents involved","type":"textarea"},
  {"key":"representative_allowed","label":"I've checked that this office lets a representative do this (no fingerprints, photo or signature needed from me in person)","type":"checkbox","required":true},
  {"key":"authorisation_letter","label":"I'll give the runner a signed authorisation letter if the office asks","type":"checkbox"}
 ]$$),
('property_check', 'Property check',
 'A video walkthrough of a flat or PG before you rent, or a look at construction progress.',
 1, 'video', 3, $$[
  {"key":"property_type","label":"Property type","type":"select","required":true,"options":["Flat","PG / hostel","House","Plot or site"]},
  {"key":"contact_name","label":"Owner or broker to meet","type":"text"},
  {"key":"contact_phone","label":"Their phone number","type":"phone"},
  {"key":"checklist","label":"What should the runner check or film?","type":"textarea","required":true,
   "help":"For example water pressure, mobile signal, the street at night"},
  {"key":"live_call","label":"I want a live video call during the visit","type":"checkbox"}
 ]$$),
('pickup_delivery', 'Pickup and delivery',
 'Documents, parcels, a repaired laptop, or anything left at a friend''s place.',
 0, 'photo', 4, $$[
  {"key":"pickup_from","label":"Pick up from","type":"text","required":true},
  {"key":"deliver_to","label":"Deliver to","type":"text","required":true},
  {"key":"item","label":"What is the item?","type":"text","required":true},
  {"key":"size","label":"Size","type":"select","required":true,"options":["Fits in a bag","Needs a bike","Needs a car"]}
 ]$$),
('bookings', 'Bookings and tickets',
 'Restaurant tables, concert and event passes, or standing in a queue for a release.',
 0, 'receipt', 5, $$[
  {"key":"booking_type","label":"Booking type","type":"select","required":true,"options":["Restaurant table","Event or concert passes","Movie tickets","Queue for a release"]},
  {"key":"venue","label":"Venue","type":"text","required":true},
  {"key":"people","label":"Number of people","type":"number","min":1,"max":50},
  {"key":"booking_for","label":"Booking date and time","type":"datetime"}
 ]$$),
('gifts', 'Surprises and gifts',
 'Deliver a cake and flowers, or set up a birthday surprise.',
 0, 'photo', 6, $$[
  {"key":"recipient","label":"Recipient's name","type":"text","required":true},
  {"key":"recipient_phone","label":"Recipient's phone number","type":"phone","required":true},
  {"key":"occasion","label":"Occasion","type":"select","options":["Birthday","Anniversary","Congratulations","Just because"]},
  {"key":"gift","label":"What should the runner buy or bring?","type":"textarea","required":true}
 ]$$),
('vehicle', 'Vehicle help',
 'Take a bike or car to the service centre and bring it back.',
 1, 'photo', 7, $$[
  {"key":"vehicle_type","label":"Vehicle","type":"select","required":true,"options":["Two-wheeler","Car"]},
  {"key":"registration","label":"Registration number","type":"text","required":true},
  {"key":"service_centre","label":"Service centre","type":"text","required":true},
  {"key":"keys_with","label":"Where are the keys?","type":"text","required":true}
 ]$$),
('other', 'Something else', 'Any other errand a local person can do for you.', 0, 'photo', 8, '[]');

-- Move tasks from the fixed task_type list to categories.
ALTER TABLE tasks DROP CONSTRAINT tasks_task_type_check;
ALTER TABLE tasks RENAME COLUMN task_type TO category;
UPDATE tasks SET category = CASE category
    WHEN 'restaurant_booking' THEN 'bookings'
    WHEN 'ticket_pickup'      THEN 'bookings'
    WHEN 'document_pickup'    THEN 'pickup_delivery'
    ELSE 'other' END;
ALTER TABLE tasks
    ADD CONSTRAINT tasks_category_fk FOREIGN KEY (category) REFERENCES categories(slug),
    ADD COLUMN details JSONB NOT NULL DEFAULT '{}',          -- answers to the category's fields
    ADD COLUMN women_runner_only BOOLEAN NOT NULL DEFAULT false;

UPDATE tasks SET details = '{"booking_type":"Restaurant table","venue":"Rooftop restaurant, Koregaon Park","people":4}'
WHERE category = 'bookings';

-- Demo runners at different tiers, so eligibility can be seen in the runner view.
UPDATE users SET trust_tier = 2, gender = 'female' WHERE id = '00000000-0000-0000-0000-000000000002';
UPDATE users SET trust_tier = 1, gender = 'male'   WHERE id = '00000000-0000-0000-0000-000000000003';
INSERT INTO users (id, name, email, role, city, location, is_verified, trust_tier, gender) VALUES
  ('00000000-0000-0000-0000-000000000004', 'Kiran (new runner)', 'kiran@example.com', 'runner', 'Pune',
   ST_SetSRID(ST_MakePoint(73.8475, 18.5308), 4326)::geography, true, 0, 'male');

-- A demo elder-assistance errand.
INSERT INTO tasks (customer_id, category, title, description, city, address, location, deadline, budget_paise,
                   details, women_runner_only)
VALUES ('00000000-0000-0000-0000-000000000001', 'elder_assist',
        'Meet my parents at Pune airport and see them into a cab',
        'They are flying in from Bengaluru for a family function.',
        'Pune', 'Pune Airport, Lohegaon', ST_SetSRID(ST_MakePoint(73.9197, 18.5822), 4326)::geography,
        now() + interval '3 days', 60000,
        jsonb_build_object('person_name', 'Mr and Mrs Rai', 'meeting_point', 'Airport arrivals',
            'journey_ref', '6E 512', 'meet_at', to_char(now() + interval '3 days', 'YYYY-MM-DD"T"HH24:MI'),
            'mobility', 'Walking stick', 'emergency_contact', '+91 90000 00000', 'languages', 'Kannada, Hindi'),
        false);
INSERT INTO task_events (task_id, from_status, to_status, actor_id, note)
SELECT id, NULL, 'posted', customer_id, 'Task created' FROM tasks WHERE category = 'elder_assist';

CREATE INDEX tasks_category_idx ON tasks (category);
