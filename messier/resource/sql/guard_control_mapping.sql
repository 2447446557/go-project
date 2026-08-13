-- 控制映射表
CREATE TABLE "guard_control_mapping" (
  "id" integer NOT NULL,
  "service_id" integer(11) NOT NULL,
  "address" integer(11) NOT NULL,
  "node_id" integer(11) NOT NULL,
  "field" text(100) NOT NULL,
  "want" text(255),
  "type" text(50) NOT NULL,
  "cmd" text,
  "description" text(255),
  "status" integer(1) NOT NULL,
  "create_time" text,
  "update_time" text,
  PRIMARY KEY ("id")
);