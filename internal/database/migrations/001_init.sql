CREATE TABLE IF NOT EXISTS "user" (
  "userId" integer PRIMARY KEY AUTOINCREMENT,
  "firstName" text,
  "lastName" text,
  "age" integer,
  "emailAddress" text NOT NULL,
  "createdAt" text DEFAULT CURRENT_TIMESTAMP NOT NULL,
  "updatedAt" text DEFAULT CURRENT_TIMESTAMP NOT NULL
);

CREATE TABLE IF NOT EXISTS "garden" (
  "gardenId" integer PRIMARY KEY AUTOINCREMENT,
  "gardenName" text NOT NULL,
  "totalSurfaceArea" real NOT NULL,
  "locationDescription" text,
  "latitude" real,
  "longitude" real,
  "createdAt" text DEFAULT CURRENT_TIMESTAMP NOT NULL,
  "updatedAt" text DEFAULT CURRENT_TIMESTAMP NOT NULL
);

CREATE TABLE IF NOT EXISTS "plant" (
  "plantId" integer PRIMARY KEY AUTOINCREMENT,
  "plantName" text NOT NULL,
  "species" text NOT NULL,
  "plantType" text NOT NULL CHECK (plantType IN ('vegetable', 'fruit', 'flower')),
  "plantationDate" text NOT NULL,
  "surfaceAreaRequired" real NOT NULL,
  "idealHumidityLevel" real NOT NULL,
  "gardenId" integer NOT NULL REFERENCES "garden" ("gardenId") ON DELETE CASCADE,
  "createdAt" text DEFAULT CURRENT_TIMESTAMP NOT NULL,
  "updatedAt" text DEFAULT CURRENT_TIMESTAMP NOT NULL
);

CREATE INDEX IF NOT EXISTS "plant_garden_id_index" ON "plant" ("gardenId");
