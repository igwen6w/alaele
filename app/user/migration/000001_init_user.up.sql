CREATE TABLE "public"."user" (
    "id"            bigserial PRIMARY KEY,
    "tenant_id"     bigint NOT NULL DEFAULT 0,        -- 租户ID，用于多商户隔离
    "phone"         varchar(20) UNIQUE NOT NULL,      -- 手机号
    "nickname"      varchar(64) DEFAULT '',           -- 昵称
    "avatar"        varchar(255) DEFAULT '',          -- 头像URL
    "status"        smallint DEFAULT 1,               -- 状态：1=正常 0=禁用
    "created_at"    timestamp NOT NULL DEFAULT now(),
    "updated_at"    timestamp NOT NULL DEFAULT now()
);

CREATE INDEX idx_user_tenant_id ON "public"."user" ("tenant_id");