-- SQL dump generated using DBML (dbml.dbdiagram.io)
-- Database: PostgreSQL
-- Generated at: 2025-08-26T18:51:40.490Z

CREATE TYPE "post" AS ENUM (
  'leader',
  'pic'
);

CREATE TABLE "Staff" (
  "id" uuid PRIMARY KEY,
  "customer_id" uuid NOT NULL,
  "post" post NOT NULL,
  "name" varchar NOT NULL,
  "sex" varchar,
  "created_at" timestamptz NOT NULL DEFAULT (now())
);

CREATE TABLE "Contact" (
  "id" uuid PRIMARY KEY,
  "customer_id" uuid NOT NULL,
  "staff_id" uuid UNIQUE,
  "phone" varchar NOT NULL,
  "mail" varchar,
  "fax" varchar,
  "created_at" timestamptz NOT NULL DEFAULT (now())
);

CREATE UNIQUE INDEX ON "Staff" ("customer_id", "post");

COMMENT ON COLUMN "Contact"."staff_id" IS 'これがnullの場合代表';

ALTER TABLE "Staff" ADD FOREIGN KEY ("id") REFERENCES "Contact" ("staff_id");
