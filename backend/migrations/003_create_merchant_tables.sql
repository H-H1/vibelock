-- ============================================================
-- VibeLock 商家入驻 + 套餐订阅表（PostgreSQL 方言）
-- 责任人：黄延中  对应需求：用户分普通用户/商家，发布商品需先付费入驻
-- 定价：一次性入门费 ¥99，含 5 个授权席位首年免费
-- 支付方式：首期微信 mock 支付，生产环境对接微信支付 API
--
-- 表设计：
--   merchants                 — 商家入驻记录（身份 + 支付信息）
--   merchant_subscriptions    — 套餐订阅与席位（plan/amount/granted_seats/seats_expire_at）
--   两表通过 user_season_id 关联，一个用户一条入驻 + 一条订阅
-- ============================================================


-- ============================================================
-- 一、商家入驻表 merchants
--     记录用户入驻事实、支付信息、状态
-- ============================================================
CREATE TABLE IF NOT EXISTS merchants (
  id                    BIGINT         GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  uuid                  BIGINT         NOT NULL,                -- Snowflake ID
  season                VARCHAR(2)     NOT NULL DEFAULT 's1',
  season_id             VARCHAR(32)    NOT NULL,                -- s1 + Snowflake

  -- 商家用户（引用 users.season_id）
  user_season_id        VARCHAR(32)    NOT NULL,                -- 入驻用户

  -- 状态：0-待支付 1-已生效 2-已过期 3-已退款
  status                SMALLINT       NOT NULL DEFAULT 0,

  -- 支付信息
  payment_season_id     VARCHAR(32),                             -- 关联支付记录 season_id
  transaction_id        VARCHAR(64),                             -- 第三方交易号（mock 时由后端生成）
  paid_at               TIMESTAMP(3),                           -- 支付成功时间

  -- 时间戳
  created_at            TIMESTAMP(3)   NOT NULL,
  updated_at            TIMESTAMP(3),
  expired_at            TIMESTAMP(3)                             -- 入驻到期时间（入门套餐永久，NULL 表示永久）
);

CREATE UNIQUE INDEX IF NOT EXISTS uk_merchants_uuid        ON merchants (uuid);
CREATE UNIQUE INDEX IF NOT EXISTS uk_merchants_season_id   ON merchants (season_id);
CREATE UNIQUE INDEX IF NOT EXISTS uk_merchants_user        ON merchants (user_season_id) WHERE status IN (1);  -- 一个用户仅一条生效记录
CREATE INDEX IF NOT EXISTS idx_merchants_user_status       ON merchants (user_season_id, status);

COMMENT ON TABLE merchants IS '商家入驻表（身份与支付信息）';
COMMENT ON COLUMN merchants.status IS '0-待支付 1-已生效 2-已过期 3-已退款';
COMMENT ON COLUMN merchants.expired_at IS '入驻到期时间，入门套餐永久为 NULL';


-- ============================================================
-- 二、商家套餐订阅表 merchant_subscriptions
--     记录套餐方案、金额、赠送席位与到期时间
--     通过 user_season_id 关联 merchants 表
-- ============================================================
CREATE TABLE IF NOT EXISTS merchant_subscriptions (
  id                    BIGINT         GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  uuid                  BIGINT         NOT NULL,
  season                VARCHAR(2)     NOT NULL DEFAULT 's1',
  season_id             VARCHAR(32)    NOT NULL,

  -- 商家用户（引用 users.season_id）
  user_season_id        VARCHAR(32)    NOT NULL,                -- 入驻用户

  -- 套餐方案
  plan                  VARCHAR(20)    NOT NULL DEFAULT 'starter', -- starter=入门/pro/enterprise
  amount                DECIMAL(12,2)  NOT NULL DEFAULT 99.00,  -- 实付金额（元）
                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          
  -- 赠送的授权席位（首年免费 5 个）
  granted_seats         INT            NOT NULL DEFAULT 5,      -- 赠送席位数
  seats_expire_at       TIMESTAMP(3),                           -- 赠送席位到期时间（首年免费 = 入驻日 + 1 年）

  -- 时间戳
  created_at            TIMESTAMP(3)   NOT NULL,
  updated_at            TIMESTAMP(3)
);

CREATE UNIQUE INDEX IF NOT EXISTS uk_merchant_subs_uuid        ON merchant_subscriptions (uuid);
CREATE UNIQUE INDEX IF NOT EXISTS uk_merchant_subs_season_id   ON merchant_subscriptions (season_id);
CREATE UNIQUE INDEX IF NOT EXISTS uk_merchant_subs_user        ON merchant_subscriptions (user_season_id);  -- 一个用户一条订阅
CREATE INDEX IF NOT EXISTS idx_merchant_subs_plan              ON merchant_subscriptions (plan);

COMMENT ON TABLE merchant_subscriptions IS '商家套餐订阅表（套餐方案与席位）';
COMMENT ON COLUMN merchant_subscriptions.user_season_id IS '入驻用户（引用 users.season_id）';
COMMENT ON COLUMN merchant_subscriptions.plan IS '套餐编码 basic=基础/advanced=进阶/scale=规模/enterprise=企业';
COMMENT ON COLUMN merchant_subscriptions.amount IS '实付金额 = 席位数量 × 套餐年费单价';
COMMENT ON COLUMN merchant_subscriptions.granted_seats IS '购买的授权席位数量';
COMMENT ON COLUMN merchant_subscriptions.seats_expire_at IS '席位到期时间（首年免费，次年起阶梯续费）';
