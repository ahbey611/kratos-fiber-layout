-- Create "greetings" table
CREATE TABLE "greetings" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "message" character varying NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("id")
);
