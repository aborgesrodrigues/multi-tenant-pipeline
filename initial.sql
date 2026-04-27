CREATE TABLE public."event" (
	id serial NOT NULL,
	event_id uuid NOT NULL,
	tenant_id varchar NOT NULL,
	user_id varchar NOT NULL,
	session_id varchar NOT NULL,
	event_type varchar NOT NULL,
	properties json NOT NULL,
	ocurred_at timestamp without time zone NOT NULL,
	correlation_id varchar NOT NULL,
	CONSTRAINT event_pk PRIMARY KEY (id)
);

ALTER TABLE public."event" ADD schema_version varchar DEFAULT 'v1' NOT NULL;
ALTER TABLE public."event" ADD device_id varchar NULL;

CREATE INDEX event_event_id_idx ON public."event" (event_id,ocurred_at);
