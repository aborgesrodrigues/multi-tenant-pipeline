CREATE TABLE public."event" (
	id serial NOT NULL,
	event_id uuid NOT NULL,
	tenant_id varchar NOT NULL,
	user_id varchar NOT NULL,
	session_id varchar NOT NULL,
	event_type varchar NOT NULL,
	properties json NOT NULL,
	ocurred_at timestamp without time zone NOT NULL,
	schema_version varchar NULL,
	device_id varchar NULL,
	CONSTRAINT event_pk PRIMARY KEY (id)
);
