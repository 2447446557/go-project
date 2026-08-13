-- 创建服务管理表
CREATE TABLE "guard_service" (
  "id" integer NOT NULL,
  "name" text(100) NOT NULL,
  "type" text(50) NOT NULL,
  "port" integer(11) NOT NULL,
  "status" integer(1) NOT NULL,
  "description" text(500),
  "create_time" text,
  "update_time" text,
  PRIMARY KEY ("id")
);

CREATE UNIQUE INDEX "uk_name"
ON "guard_service" (
  "name" ASC
);

CREATE UNIQUE INDEX "uk_port"
ON "guard_service" (
  "port" ASC
);