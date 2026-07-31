-- ============================================================
-- VibeLock 统一重建全部表（DROP → CREATE）
-- 变更：所有表统一添加 user_season_id，删除重复的 merchant_season_id/buyer_season_id
-- 合并了 001 + 002 + 003 + 004 四份迁移文件
-- 无外键 | 无唯一键(除 uuid/season_id 外) | user_season_id 建索引
-- ============================================================

-- ============================================================
-- 第一阶段：按依赖逆序全部删除
-- ============================================================
DROP TABLE IF EXISTS review_logs          CASCADE;
DROP TABLE IF EXISTS product_packages    CASCADE;
DROP TABLE IF EXISTS payments           CASCADE;
DROP TABLE IF EXISTS orders             CASCADE;
DROP TABLE IF EXISTS products           CASCADE;
DROP TABLE IF EXISTS merchant_subscriptions CASCADE;
DROP TABLE IF EXISTS merchants          CASCADE;
DROP TABLE IF EXISTS merchant_plans     CASCADE;
DROP TABLE IF EXISTS verification_codes CASCADE;
DROP TABLE IF EXISTS login_logs         CASCADE;
DROP TABLE IF EXISTS user_oauths        CASCADE;
DROP TABLE IF EXISTS user_profiles      CASCADE;
DROP TABLE IF EXISTS users              CASCADE;

-- ============================================================
-- 第二阶段：按依赖顺序全部重建
-- ============================================================

-- ============================================================
-- 1. 核心用户表 users
-- ============================================================
CREATE TABLE IF NOT EXISTS users (
  id              BIGINT       GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  uuid            BIGINT       NOT NULL,
  season          VARCHAR(2)   NOT NULL DEFAULT 's1',
  season_id       VARCHAR(32)  NOT NULL,
  user_season_id  VARCHAR(32)  NOT NULL,  -- = season_id，统一索引字段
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
CREATE UNIQUE INDEX IF NOT EXISTS uk_users_email     ON users (email);
CREATE UNIQUE INDEX IF NOT EXISTS uk_users_phone     ON users (country_code, phone);
CREATE INDEX IF NOT EXISTS idx_users_user            ON users (user_season_id);
COMMENT ON TABLE users IS '核心用户表';

-- ============================================================
-- 2. 用户扩展信息表 user_profiles
-- ============================================================
CREATE TABLE IF NOT EXISTS user_profiles (
  id              BIGINT       GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  uuid            BIGINT       NOT NULL,
  season_id       VARCHAR(32)  NOT NULL,
  user_season_id  VARCHAR(32)  NOT NULL,  -- 所属用户
  nickname        VARCHAR(50),
  avatar_url      VARCHAR(255),
  gender          SMALLINT     NOT NULL DEFAULT 0,
  birthday        DATE,
  bio             TEXT,
  extra           JSONB,
  updated_at      TIMESTAMP(3)
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_profiles_uuid      ON user_profiles (uuid);
CREATE UNIQUE INDEX IF NOT EXISTS uk_profiles_season_id ON user_profiles (season_id);
CREATE INDEX IF NOT EXISTS idx_profiles_user            ON user_profiles (user_season_id);
COMMENT ON TABLE user_profiles IS '用户扩展信息表';

-- ============================================================
-- 3. 第三方登录关联表 user_oauths
-- ============================================================
CREATE TABLE IF NOT EXISTS user_oauths (
  id                BIGINT       GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  uuid              BIGINT       NOT NULL,
  season_id         VARCHAR(32)  NOT NULL,
  user_season_id    VARCHAR(32)  NOT NULL,  -- 所属用户
  provider          VARCHAR(20)  NOT NULL,
  provider_user_id  VARCHAR(100) NOT NULL,
  access_token      TEXT,
  refresh_token     TEXT,
  expires_at        TIMESTAMP(3),
  bind_at           TIMESTAMP(3) NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_oauths_uuid          ON user_oauths (uuid);
CREATE UNIQUE INDEX IF NOT EXISTS uk_oauth_provider_user  ON user_oauths (provider, provider_user_id);
CREATE INDEX IF NOT EXISTS idx_oauth_user                 ON user_oauths (user_season_id);
CREATE INDEX IF NOT EXISTS idx_oauth_season_id            ON user_oauths (season_id);
COMMENT ON TABLE user_oauths IS '第三方登录关联表';

-- ============================================================
-- 4. 登录日志表 login_logs
-- ============================================================
CREATE TABLE IF NOT EXISTS login_logs (
  id                 BIGINT       GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  uuid               BIGINT       NOT NULL,
  season_id          VARCHAR(32),
  user_season_id     VARCHAR(32),           -- 登录用户（可为 NULL，登录失败时无关联用户）
  login_type         SMALLINT     NOT NULL DEFAULT 1,
  username_or_phone  VARCHAR(100),
  ip                 VARCHAR(45),
  user_agent         VARCHAR(255),
  status             SMALLINT     NOT NULL DEFAULT 0,
  failed_reason      VARCHAR(50),
  created_at         TIMESTAMP(3) NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_login_logs_uuid       ON login_logs (uuid);
CREATE INDEX IF NOT EXISTS idx_login_logs_user             ON login_logs (user_season_id);
CREATE INDEX IF NOT EXISTS idx_login_logs_season_id        ON login_logs (season_id);
CREATE INDEX IF NOT EXISTS idx_login_logs_created_at       ON login_logs (created_at);
COMMENT ON TABLE login_logs IS '登录日志表';

-- ============================================================
-- 5. 验证码表 verification_codes
-- ============================================================
CREATE TABLE IF NOT EXISTS verification_codes (
  id              BIGINT       GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  uuid            BIGINT       NOT NULL,
  user_season_id  VARCHAR(32),           -- 关联用户（未知用户为 NULL）
  identifier      VARCHAR(100) NOT NULL,
  code_hash       CHAR(64)     NOT NULL,
  type            VARCHAR(20)  NOT NULL,
  expires_at      TIMESTAMP(3) NOT NULL,
  used_at         TIMESTAMP(3),
  created_at      TIMESTAMP(3) NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_verify_uuid      ON verification_codes (uuid);
CREATE INDEX IF NOT EXISTS idx_verify_user           ON verification_codes (user_season_id);
CREATE INDEX IF NOT EXISTS idx_verify_identifier      ON verification_codes (identifier, type, used_at);
COMMENT ON TABLE verification_codes IS '验证码表';

-- ============================================================
-- 6. 商家套餐配置表 merchant_plans（静态字典）
-- ============================================================
CREATE TABLE IF NOT EXISTS merchant_plans (
  id                BIGINT       GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  uuid              BIGINT       NOT NULL,
  season            VARCHAR(2)   NOT NULL DEFAULT 's1',
  season_id         VARCHAR(32)  NOT NULL,
  name              VARCHAR(50)  NOT NULL,
  code              VARCHAR(20)  NOT NULL,
  price             DECIMAL(12,2) NOT NULL,
  duration_days     INT          NOT NULL DEFAULT 365,
  granted_seats     INT          NOT NULL DEFAULT 5,
  description       TEXT,
  is_active         BOOLEAN      NOT NULL DEFAULT TRUE,
  created_at        TIMESTAMP(3) NOT NULL,
  updated_at        TIMESTAMP(3)
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_plans_uuid      ON merchant_plans (uuid);
CREATE UNIQUE INDEX IF NOT EXISTS uk_plans_season_id ON merchant_plans (season_id);
CREATE UNIQUE INDEX IF NOT EXISTS uk_plans_code      ON merchant_plans (code);
COMMENT ON TABLE merchant_plans IS '商家套餐配置表（字典数据，无 user_season_id）';

-- 初始化 4 档套餐数据（按商业模式文档 L115-120）
-- ============================================================
INSERT INTO merchant_plans (uuid, season, season_id, code, name, sort, min_seats, max_seats, unit_price_year, unit_price_month, price, description, status, created_at)
VALUES
  (680770498303432700, 's1', 's1680770498303432700', 'basic',      '基础', 4, 1,  5,   90.00,  7.50, 90.00, '首年免费，次年起 ¥90/个/年', 1, NOW()),
  (680770498303432701, 's1', 's1680770498303432701', 'advanced',   '进阶', 3, 6,  20,  180.00, 15.00, 180.00, '¥15/个/月，¥180/个/年',    1, NOW()),
  (680770498303432702, 's1', 's1680770498303432702', 'scale',      '规模', 2, 21, 100, 120.00, 10.00, 120.00, '¥10/个/月，¥120/个/年',    1, NOW()),
  (680770498303432703, 's1', 's1680770498303432703', 'enterprise', '企业', 1, 100, 0,   60.00,  5.00, 60.00, '¥5/个/月，¥60/个/年',      1, NOW())
ON CONFLICT (code) DO NOTHING;

-- ============================================================
-- 7. 商家入驻表 merchants
-- ============================================================
CREATE TABLE IF NOT EXISTS merchants (
  id                    BIGINT         GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  uuid                  BIGINT         NOT NULL,
  season                VARCHAR(2)     NOT NULL DEFAULT 's1',
  season_id             VARCHAR(32)    NOT NULL,
  user_season_id        VARCHAR(32)    NOT NULL,                -- 入驻用户
  status                SMALLINT       NOT NULL DEFAULT 0,      -- 0-待支付 1-已生效 2-已过期 3-已退款
  payment_season_id     VARCHAR(32),                             -- 关联支付记录
  transaction_id        VARCHAR(64),                             -- 第三方交易号
  paid_at               TIMESTAMP(3),                           -- 支付成功时间
  created_at            TIMESTAMP(3)   NOT NULL,
  updated_at            TIMESTAMP(3),
  expired_at            TIMESTAMP(3)                             -- 入驻到期（NULL=永久）
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_merchants_uuid        ON merchants (uuid);
CREATE UNIQUE INDEX IF NOT EXISTS uk_merchants_season_id   ON merchants (season_id);
CREATE UNIQUE INDEX IF NOT EXISTS uk_merchants_user        ON merchants (user_season_id) WHERE status IN (1);
CREATE INDEX IF NOT EXISTS idx_merchants_user_status       ON merchants (user_season_id, status);
COMMENT ON TABLE merchants IS '商家入驻表';
COMMENT ON COLUMN merchants.status IS '0-待支付 1-已生效 2-已过期 3-已退款';

-- ============================================================
-- 8. 商家套餐订阅表 merchant_subscriptions
-- ============================================================
CREATE TABLE IF NOT EXISTS merchant_subscriptions (
  id                    BIGINT         GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  uuid                  BIGINT         NOT NULL,
  season                VARCHAR(2)     NOT NULL DEFAULT 's1',
  season_id             VARCHAR(32)    NOT NULL,
  user_season_id        VARCHAR(32)    NOT NULL,                -- 入驻用户
  plan                  VARCHAR(20)    NOT NULL DEFAULT 'starter',
  amount                DECIMAL(12,2)  NOT NULL DEFAULT 99.00,
  granted_seats         INT            NOT NULL DEFAULT 5,
  seats_expire_at       TIMESTAMP(3),
  created_at            TIMESTAMP(3)   NOT NULL,
  updated_at            TIMESTAMP(3)
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_merchant_subs_uuid        ON merchant_subscriptions (uuid);
CREATE UNIQUE INDEX IF NOT EXISTS uk_merchant_subs_season_id   ON merchant_subscriptions (season_id);
CREATE UNIQUE INDEX IF NOT EXISTS uk_merchant_subs_user        ON merchant_subscriptions (user_season_id);
CREATE INDEX IF NOT EXISTS idx_merchant_subs_plan              ON merchant_subscriptions (plan);
COMMENT ON TABLE merchant_subscriptions IS '商家套餐订阅表';

-- ============================================================
-- 9. 商品表 products
--     user_season_id 替代原 merchant_season_id（商家即用户）
-- ============================================================
CREATE TABLE IF NOT EXISTS products (
  id                    BIGINT         GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  uuid                  BIGINT         NOT NULL,
  season                VARCHAR(2)     NOT NULL DEFAULT 's1',
  season_id             VARCHAR(32)    NOT NULL,
  user_season_id        VARCHAR(32)    NOT NULL,                -- 发布商品的商家用户
  name                  VARCHAR(128)   NOT NULL,
  subtitle              VARCHAR(255),
  description           TEXT,
  category              VARCHAR(32)    NOT NULL DEFAULT 'other',
  tags                  JSONB,
  cover_image           VARCHAR(255),
  images                JSONB,
  system_requirements   TEXT,
  changelog             TEXT,
  price                 DECIMAL(12,2)  NOT NULL DEFAULT 0,
  license_type          SMALLINT       NOT NULL DEFAULT 1,      -- 1-永久 2-按年 3-按月
  license_duration_days INT,
  max_devices           INT            NOT NULL DEFAULT 1,
  renewal_price         DECIMAL(12,2),
  sales_count           INT            NOT NULL DEFAULT 0,
  rating                DECIMAL(3,2)   NOT NULL DEFAULT 0,
  review_count          INT            NOT NULL DEFAULT 0,
  status                SMALLINT       NOT NULL DEFAULT 0,      -- 0-草稿 1-待审核 2-已上架 3-已下架 4-已封禁
  review_remark         VARCHAR(500),                           -- 审核意见
  sort_weight           INT            NOT NULL DEFAULT 0,
  created_at            TIMESTAMP(3)   NOT NULL,
  updated_at            TIMESTAMP(3),
  deleted_at            TIMESTAMP(3)
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_products_uuid       ON products (uuid);
CREATE UNIQUE INDEX IF NOT EXISTS uk_products_season_id  ON products (season_id);
CREATE INDEX IF NOT EXISTS idx_products_user_status      ON products (user_season_id, status);
CREATE INDEX IF NOT EXISTS idx_products_category         ON products (category, status, sort_weight);
CREATE INDEX IF NOT EXISTS idx_products_created          ON products (created_at);
COMMENT ON TABLE products IS '商品表';

-- ============================================================
-- 10. 安装包表 product_packages
--      user_season_id 继承自关联商品，方便按用户维度查询
-- ============================================================
CREATE TABLE IF NOT EXISTS product_packages (
  id                    BIGINT         GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  uuid                  BIGINT         NOT NULL,
  season                VARCHAR(2)     NOT NULL DEFAULT 's1',
  season_id             VARCHAR(32)    NOT NULL,
  product_season_id     VARCHAR(32)    NOT NULL,                -- 所属商品
  user_season_id        VARCHAR(32)    NOT NULL,                -- 商品所属用户（冗余，继承自 products）
  version               VARCHAR(32)    NOT NULL,
  file_path             VARCHAR(512)   NOT NULL,
  file_size             BIGINT         NOT NULL DEFAULT 0,
  checksum              VARCHAR(64)    NOT NULL,
  changelog             TEXT,
  download_count        INT            NOT NULL DEFAULT 0,
  status                SMALLINT       NOT NULL DEFAULT 0,      -- 0-正常 1-已弃用 2-已删除
  is_latest             BOOLEAN        NOT NULL DEFAULT FALSE,
  created_at            TIMESTAMP(3)   NOT NULL,
  updated_at            TIMESTAMP(3)
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_packages_uuid           ON product_packages (uuid);
CREATE UNIQUE INDEX IF NOT EXISTS uk_packages_season_id      ON product_packages (season_id);
CREATE UNIQUE INDEX IF NOT EXISTS uk_packages_product_ver    ON product_packages (product_season_id, version);
CREATE INDEX IF NOT EXISTS idx_packages_product              ON product_packages (product_season_id, status, is_latest);
CREATE INDEX IF NOT EXISTS idx_packages_user                 ON product_packages (user_season_id);
COMMENT ON TABLE product_packages IS '安装包表';

-- ============================================================
-- 11. 订单表 orders
--      user_season_id = 买家用户（替代原 buyer_season_id）
--      保留 merchant_season_id（交易对方商家）
-- ============================================================
CREATE TABLE IF NOT EXISTS orders (
  id                    BIGINT         GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  uuid                  BIGINT         NOT NULL,
  season                VARCHAR(2)     NOT NULL DEFAULT 's1',
  season_id             VARCHAR(32)    NOT NULL,
  product_season_id     VARCHAR(32)    NOT NULL,
  user_season_id        VARCHAR(32)    NOT NULL,                -- 买家用户（替代 buyer_season_id）
  merchant_season_id    VARCHAR(32)    NOT NULL,                -- 商家用户
  product_name          VARCHAR(128)   NOT NULL,
  product_cover         VARCHAR(255),
  unit_price            DECIMAL(12,2)  NOT NULL,
  quantity              INT            NOT NULL DEFAULT 1,
  total_amount          DECIMAL(12,2)  NOT NULL,
  license_type          SMALLINT       NOT NULL,
  license_duration_days INT,
  max_devices           INT            NOT NULL DEFAULT 1,
  status                SMALLINT       NOT NULL DEFAULT 0,      -- 0-待支付 1-已支付 2-已激活 3-已过期 4-已退款 5-已取消
  paid_at               TIMESTAMP(3),
  license_expires_at    TIMESTAMP(3),
  cancelled_at          TIMESTAMP(3),
  refunded_at           TIMESTAMP(3),
  renew_from_order_id   VARCHAR(32),
  payment_method        VARCHAR(20),
  created_at            TIMESTAMP(3)   NOT NULL,
  updated_at            TIMESTAMP(3),
  deleted_at            TIMESTAMP(3)
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_orders_uuid      ON orders (uuid);
CREATE UNIQUE INDEX IF NOT EXISTS uk_orders_season_id ON orders (season_id);
CREATE INDEX IF NOT EXISTS idx_orders_user            ON orders (user_season_id, status, created_at);
CREATE INDEX IF NOT EXISTS idx_orders_merchant        ON orders (merchant_season_id, status, created_at);
CREATE INDEX IF NOT EXISTS idx_orders_product         ON orders (product_season_id, created_at);
CREATE INDEX IF NOT EXISTS idx_orders_renew_from      ON orders (renew_from_order_id);
COMMENT ON TABLE orders IS '订单表';

-- ============================================================
-- 12. 支付记录表 payments
--      user_season_id = 支付用户（替代原 buyer_season_id）
--      保留 merchant_season_id（收款商家）
-- ============================================================
CREATE TABLE IF NOT EXISTS payments (
  id                    BIGINT         GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  uuid                  BIGINT         NOT NULL,
  season                VARCHAR(2)     NOT NULL DEFAULT 's1',
  season_id             VARCHAR(32)    NOT NULL,
  order_season_id       VARCHAR(32)    NOT NULL,
  user_season_id        VARCHAR(32)    NOT NULL,                -- 支付用户（替代 buyer_season_id）
  merchant_season_id    VARCHAR(32)    NOT NULL,                -- 收款商家
  amount                DECIMAL(12,2)  NOT NULL,
  method                VARCHAR(20)    NOT NULL DEFAULT 'mock',
  status                SMALLINT       NOT NULL DEFAULT 0,      -- 0-待支付 1-已支付 2-失败 3-已退款
  transaction_id        VARCHAR(64),
  callback_payload      TEXT,
  paid_at               TIMESTAMP(3),
  refunded_at           TIMESTAMP(3),
  refund_reason         VARCHAR(255),
  created_at            TIMESTAMP(3)   NOT NULL,
  updated_at            TIMESTAMP(3)
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_payments_uuid        ON payments (uuid);
CREATE UNIQUE INDEX IF NOT EXISTS uk_payments_season_id   ON payments (season_id);
CREATE UNIQUE INDEX IF NOT EXISTS uk_payments_transaction ON payments (transaction_id) WHERE transaction_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_payments_order             ON payments (order_season_id, status);
CREATE INDEX IF NOT EXISTS idx_payments_user              ON payments (user_season_id, status, created_at);
CREATE INDEX IF NOT EXISTS idx_payments_merchant          ON payments (merchant_season_id, status, created_at);
COMMENT ON TABLE payments IS '支付记录表';

-- ============================================================
-- 13. 审核记录表 review_logs
--      user_season_id = 被审核商品的商家用户（继承自 products）
-- ============================================================
CREATE TABLE IF NOT EXISTS review_logs (
  id                    BIGINT         GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  uuid                  BIGINT         NOT NULL,
  season                VARCHAR(2)     NOT NULL DEFAULT 's1',
  season_id             VARCHAR(32)    NOT NULL,
  product_season_id     VARCHAR(32)    NOT NULL,                -- 被审核商品
  user_season_id        VARCHAR(32)    NOT NULL,                -- 被审核商品的商家用户
  admin_season_id       VARCHAR(32)    NOT NULL,                -- 审核管理员
  action                VARCHAR(10)    NOT NULL,                -- approve / reject
  reason                VARCHAR(500),                           -- 审核意见
  created_at            TIMESTAMP(3)   NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_review_logs_uuid         ON review_logs (uuid);
CREATE UNIQUE INDEX IF NOT EXISTS uk_review_logs_season_id    ON review_logs (season_id);
CREATE INDEX IF NOT EXISTS idx_review_logs_product            ON review_logs (product_season_id);
CREATE INDEX IF NOT EXISTS idx_review_logs_user               ON review_logs (user_season_id, created_at);
COMMENT ON TABLE review_logs IS '审核记录表';
