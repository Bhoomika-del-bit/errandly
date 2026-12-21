-- Demo data for local development (fixed ids so the frontend can use them before sign-in exists).
INSERT INTO users (id, name, email, role, city, location, is_verified) VALUES
  ('00000000-0000-0000-0000-000000000001', 'Demo Customer', 'customer@example.com', 'customer', 'Bengaluru', NULL, true),
  ('00000000-0000-0000-0000-000000000002', 'Asha (runner)', 'asha@example.com', 'runner', 'Pune',
     ST_SetSRID(ST_MakePoint(73.8567, 18.5204), 4326)::geography, true),
  ('00000000-0000-0000-0000-000000000003', 'Rahul (runner)', 'rahul@example.com', 'runner', 'Pune',
     ST_SetSRID(ST_MakePoint(73.8077, 18.5590), 4326)::geography, true);

INSERT INTO tasks (customer_id, task_type, title, description, city, address, location, deadline, budget_paise, raw_request) VALUES
  ('00000000-0000-0000-0000-000000000001', 'restaurant_booking',
   'Book a table for 4 at a rooftop place', 'Parents'' anniversary, prefer a quiet corner.',
   'Pune', 'Koregaon Park', ST_SetSRID(ST_MakePoint(73.8936, 18.5362), 4326)::geography,
   now() + interval '2 days', 30000,
   'Book a rooftop table for 4 in Koregaon Park this Saturday 8pm for my parents'' anniversary');

INSERT INTO task_events (task_id, from_status, to_status, actor_id, note)
SELECT id, NULL, 'posted', customer_id, 'Task created' FROM tasks;
