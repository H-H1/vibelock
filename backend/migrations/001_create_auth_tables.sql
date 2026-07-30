-- ============================================================
-- 删除所有表（按依赖关系逆序删除）
-- ============================================================

-- 删除验证码表
DROP TABLE IF EXISTS verification_codes;

-- 删除登录日志表
DROP TABLE IF EXISTS login_logs;

-- 删除第三方登录关联表
DROP TABLE IF EXISTS user_oauths;

-- 删除用户扩展信息表
DROP TABLE IF EXISTS user_profiles;

-- 删除核心用户表
DROP TABLE IF EXISTS users;

-- ============================================================
-- VibeLock 用户认证系统初始化（PostgreSQL 方言）
-- ============================================================

-- 一、核心用户表
CREATE TABLE IF NOT EXISTS users (
  id              BIGINT       GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  uuid            BIGINT       NOT NULL,
  season          VARCHAR(2)   NOT NULL DEFAULT 's1',
  season_id       VARCHAR(32)  NOT NULL,
  username        VARCHAR(32),
  is_admin        BOOLEAN      DEFAULT FALSE,
  email           VARCHAR(100),
  country_code    VARCHAR(8)   DEFAULT '+86',
  phone           VARCHAR(20),
  password_hash   VARCHAR(255) NOT NULL,
  status          SMALLINT     NOT NULL DEFAULT 0,
  register_ip     VARCHAR(45),
  register_at     TIMESTAMP(3) NOT NULL,
  last_login_at   TIMESTAMP(3),
  last_login_ip   VARCHAR(45),
  deleted_at      TIMESTAMP(3)
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_users_uuid      ON users (uuid);
CREATE UNIQUE INDEX IF NOT EXISTS uk_users_season_id ON users (season_id);
CREATE UNIQUE INDEX IF NOT EXISTS uk_users_username  ON users (username);
CREATE UNIQUE INDEX IF NOT EXISTS uk_users_email    ON users (email);
CREATE UNIQUE INDEX IF NOT EXISTS uk_users_phone    ON users (country_code, phone);
COMMENT ON TABLE users IS '核心用户表';

-- 二、扩展信息表
CREATE TABLE IF NOT EXISTS user_profiles (
  id          BIGINT       GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  uuid        BIGINT       NOT NULL,                 -- Snowflake ID（对外数值标识）
  season_id   VARCHAR(32)  NOT NULL,
  nickname    VARCHAR(50),
  avatar_url  VARCHAR(255),
  gender      SMALLINT     NOT NULL DEFAULT 0,
  birthday    DATE,
  bio         TEXT,
  extra       JSONB,
  updated_at  TIMESTAMP(3)
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_profiles_uuid      ON user_profiles (uuid);
CREATE UNIQUE INDEX IF NOT EXISTS uk_profiles_season_id ON user_profiles (season_id);
COMMENT ON TABLE user_profiles IS '用户扩展信息表';

-- 三、第三方登录关联表
CREATE TABLE IF NOT EXISTS user_oauths (
  id                BIGINT       GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  uuid              BIGINT       NOT NULL,                 -- Snowflake ID（对外数值标识）
  season_id         VARCHAR(32)  NOT NULL,
  provider          VARCHAR(20)  NOT NULL,
  provider_user_id  VARCHAR(100) NOT NULL,
  access_token      TEXT,
  refresh_token     TEXT,
  expires_at        TIMESTAMP(3),
  bind_at           TIMESTAMP(3) NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_oauths_uuid          ON user_oauths (uuid);
CREATE UNIQUE INDEX IF NOT EXISTS uk_oauth_provider_user  ON user_oauths (provider, provider_user_id);
CREATE INDEX IF NOT EXISTS idx_oauth_season_id            ON user_oauths (season_id);
COMMENT ON TABLE user_oauths IS '第三方登录关联表';

-- 四、登录日志/风控表
CREATE TABLE IF NOT EXISTS login_logs (
  id                 BIGINT       GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  uuid               BIGINT       NOT NULL,                 -- Snowflake ID（对外数值标识）
  season_id          VARCHAR(32),
  login_type         SMALLINT     NOT NULL DEFAULT 1,
  username_or_phone  VARCHAR(100),
  ip                 VARCHAR(45),
  user_agent         VARCHAR(255),
  status             SMALLINT     NOT NULL DEFAULT 0,
  failed_reason      VARCHAR(50),
  created_at         TIMESTAMP(3) NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_login_logs_uuid       ON login_logs (uuid);
CREATE INDEX IF NOT EXISTS idx_login_logs_season_id        ON login_logs (season_id);
CREATE INDEX IF NOT EXISTS idx_login_logs_created_at       ON login_logs (created_at);
COMMENT ON TABLE login_logs IS '登录日志表';

-- 五、验证码表
CREATE TABLE IF NOT EXISTS verification_codes (
  id          BIGINT       GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  uuid        BIGINT       NOT NULL,                 -- Snowflake ID（对外数值标识）
  identifier  VARCHAR(100) NOT NULL,
  code_hash   CHAR(64)     NOT NULL,
  type        VARCHAR(20)  NOT NULL,
  expires_at  TIMESTAMP(3) NOT NULL,
  used_at     TIMESTAMP(3),
  created_at  TIMESTAMP(3) NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_verify_uuid      ON verification_codes (uuid);
CREATE INDEX IF NOT EXISTS idx_verify_identifier      ON verification_codes (identifier, type, used_at);
COMMENT ON TABLE verification_codes IS '验证码表';