-- VibeLock 用户认证系统初始化（PostgreSQL 方言）
-- 约定：所有表不使用外键约束，关联关系在应用层维护
-- 说明：启动后端时 GORM AutoMigrate 会自动建表，本文件供手动初始化/审查使用

-- ============================================================
-- 一、核心用户表
-- ============================================================
CREATE TABLE IF NOT EXISTS users (
  id              BIGINT       GENERATED ALWAYS AS IDENTITY PRIMARY KEY,  -- 内部主键，绝不对外暴露
  uuid            BIGINT       NOT NULL,                -- 对外暴露的用户唯一标识（Snowflake ID）
  season          VARCHAR(2)   NOT NULL DEFAULT 's1',   -- 赛季标识，如 s1/s2
  season_id       VARCHAR(32)  NOT NULL,                -- 赛季ID = season + uuid，如 s17456231890456781234
  username        VARCHAR(32),                          -- 登录名，仅字母数字下划线
  email           VARCHAR(100),                         -- 邮箱，存储前统一转小写
  country_code    VARCHAR(8)   DEFAULT '+86',           -- 国际区号
  phone           VARCHAR(20),                          -- 手机号
  password_hash   VARCHAR(255) NOT NULL,                -- bcrypt 哈希，长度留足算法升级余量
  status          SMALLINT     NOT NULL DEFAULT 0,      -- 0-未激活 1-正常 2-冻结 3-已注销
  register_ip     VARCHAR(45),                          -- 注册IP（支持IPv6）
  register_at     TIMESTAMP(3) NOT NULL,                -- 注册时间（毫秒精度）
  last_login_at   TIMESTAMP(3),                         -- 最后登录时间
  last_login_ip   VARCHAR(45),                          -- 最后登录IP
  deleted_at      TIMESTAMP(3)                          -- 软删除标记，登录时检查 IS NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_users_uuid      ON users (uuid);
CREATE UNIQUE INDEX IF NOT EXISTS uk_users_season_id ON users (season_id);
CREATE UNIQUE INDEX IF NOT EXISTS uk_users_username  ON users (username);
CREATE UNIQUE INDEX IF NOT EXISTS uk_users_email    ON users (email);
CREATE UNIQUE INDEX IF NOT EXISTS uk_users_phone    ON users (country_code, phone);
COMMENT ON TABLE users IS '核心用户表';

-- ============================================================
-- 二、扩展信息表（拆分非核心字段，减小 users 行宽）
-- ============================================================
CREATE TABLE IF NOT EXISTS user_profiles (
  id          BIGINT       GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  season_id   VARCHAR(32)  NOT NULL,                    -- 赛季ID，关联 users.season_id
  nickname    VARCHAR(50),                              -- 昵称，允许表情符号
  avatar_url  VARCHAR(255),                             -- 头像URL
  gender      SMALLINT     NOT NULL DEFAULT 0,          -- 0-未知 1-男 2-女
  birthday    DATE,                                     -- 生日
  bio         TEXT,                                     -- 个人简介
  extra       JSONB,                                    -- 扩展属性预留，避免频繁DDL
  updated_at  TIMESTAMP(3)
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_profiles_season_id ON user_profiles (season_id);
COMMENT ON TABLE user_profiles IS '用户扩展信息表';

-- ============================================================
-- 三、第三方登录关联表（微信/Google/GitHub 等）
-- ============================================================
CREATE TABLE IF NOT EXISTS user_oauths (
  id                BIGINT       GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  season_id         VARCHAR(32)  NOT NULL,              -- 赛季ID，关联 users.season_id
  provider          VARCHAR(20)  NOT NULL,              -- 平台名 wechat/google/github
  provider_user_id  VARCHAR(100) NOT NULL,              -- 第三方平台唯一用户ID
  access_token      TEXT,                               -- 访问令牌（应用层加密存储）
  refresh_token     TEXT,                               -- 刷新令牌（应用层加密存储）
  expires_at        TIMESTAMP(3),                       -- Token过期时间
  bind_at           TIMESTAMP(3) NOT NULL               -- 绑定时间
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_oauth_provider_user ON user_oauths (provider, provider_user_id);
CREATE INDEX IF NOT EXISTS idx_oauth_season_id ON user_oauths (season_id);
COMMENT ON TABLE user_oauths IS '第三方登录关联表';

-- ============================================================
-- 四、登录日志/风控表（数据量大时可按月分区或接入ELK）
-- ============================================================
CREATE TABLE IF NOT EXISTS login_logs (
  id                 BIGINT       GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  season_id          VARCHAR(32),                       -- 赛季ID，登录失败未知用户时为空
  login_type         SMALLINT     NOT NULL DEFAULT 1,   -- 1-密码 2-短信 3-OAuth
  username_or_phone  VARCHAR(100),                      -- 用户输入的原始登录标识
  ip                 VARCHAR(45),
  user_agent         VARCHAR(255),
  status             SMALLINT     NOT NULL DEFAULT 0,   -- 0-失败 1-成功
  failed_reason      VARCHAR(50),                       -- 密码错误/账号冻结等
  created_at         TIMESTAMP(3) NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_login_logs_season_id  ON login_logs (season_id);
CREATE INDEX IF NOT EXISTS idx_login_logs_created_at ON login_logs (created_at);
COMMENT ON TABLE login_logs IS '登录日志表';

-- ============================================================
-- 五、验证码表（注册/登录/密码重置通用，code 存哈希）
-- ============================================================
CREATE TABLE IF NOT EXISTS verification_codes (
  id          BIGINT       GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  identifier  VARCHAR(100) NOT NULL,                    -- 邮箱或手机号
  code_hash   CHAR(64)     NOT NULL,                    -- 验证码的SHA-256哈希，不存明文
  type        VARCHAR(20)  NOT NULL,                    -- register/login/reset
  expires_at  TIMESTAMP(3) NOT NULL,                    -- 过期时间（TTL）
  used_at     TIMESTAMP(3),                             -- 使用时间，NULL表示未使用
  created_at  TIMESTAMP(3) NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_verify_identifier ON verification_codes (identifier, type, used_at);
COMMENT ON TABLE verification_codes IS '验证码表';

-- ============================================================
-- 六、存量数据库迁移脚本（从旧 user_id BIGINT 升级到 season_id VARCHAR(32)）
-- 适用场景：已有数据库需要升级到赛季 ID 体系时执行
-- ============================================================

-- users 表：新增 season / season_id 列
ALTER TABLE users ADD COLUMN IF NOT EXISTS season    VARCHAR(2)  NOT NULL DEFAULT 's1';
ALTER TABLE users ADD COLUMN IF NOT EXISTS season_id VARCHAR(32) NOT NULL DEFAULT '';

-- 回填 users.season_id = season + uuid
UPDATE users SET season_id = season || uuid::text WHERE season_id = '';
CREATE UNIQUE INDEX IF NOT EXISTS uk_users_season_id ON users (season_id);

-- user_profiles 表：user_id(BIGINT) -> season_id(VARCHAR(32))
ALTER TABLE user_profiles DROP COLUMN IF EXISTS user_id;
ALTER TABLE user_profiles ADD COLUMN IF NOT EXISTS season_id VARCHAR(32);
CREATE UNIQUE INDEX IF NOT EXISTS uk_profiles_season_id ON user_profiles (season_id);

-- user_oauths 表：user_id(BIGINT) -> season_id(VARCHAR(32))
ALTER TABLE user_oauths DROP COLUMN IF EXISTS user_id;
ALTER TABLE user_oauths ADD COLUMN IF NOT EXISTS season_id VARCHAR(32);
CREATE INDEX IF NOT EXISTS idx_oauth_season_id ON user_oauths (season_id);

-- login_logs 表：user_id(BIGINT) -> season_id(VARCHAR(32))
ALTER TABLE login_logs DROP COLUMN IF EXISTS user_id;
ALTER TABLE login_logs ADD COLUMN IF NOT EXISTS season_id VARCHAR(32);
CREATE INDEX IF NOT EXISTS idx_login_logs_season_id ON login_logs (season_id);
