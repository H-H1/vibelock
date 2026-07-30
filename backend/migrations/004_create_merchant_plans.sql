-- ============================================================
-- VibeLock 商家套餐表（PostgreSQL 方言）
-- 责任人：黄延中  对应需求：4 档阶梯套餐可选，按席位数 × 单价计算年费
-- 定价来源：Doc/VibeLock商业模式.md L115-120
-- ============================================================

CREATE TABLE IF NOT EXISTS merchant_plans (
  id                    BIGINT         GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  uuid                  BIGINT         NOT NULL,
  season                VARCHAR(2)     NOT NULL DEFAULT 's1',
  season_id             VARCHAR(32)    NOT NULL,

  -- 套餐标识
  code                  VARCHAR(20)    NOT NULL,                -- 唯一编码：basic/advanced/scale/enterprise
  name                  VARCHAR(20)    NOT NULL,                -- 档位名：基础/进阶/规模/企业
  sort                  INT            NOT NULL DEFAULT 0,      -- 排序权重（越大越靠前）

  -- 席位范围
  min_seats             INT            NOT NULL,                -- 最少席位数
  max_seats             INT            NOT NULL,                -- 最多席位数（0 表示不限）

  -- 定价
  unit_price_year       DECIMAL(10,2)  NOT NULL,                -- 年费单价（元/席位/年）
  unit_price_month      DECIMAL(10,2)  NOT NULL,                -- 月费单价（元/席位/月）

  -- 描述
  description           VARCHAR(255),                           -- 套餐描述

  -- 状态：1-启用 0-停用
  status                SMALLINT       NOT NULL DEFAULT 1,

  -- 时间戳
  created_at            TIMESTAMP(3)   NOT NULL,
  updated_at            TIMESTAMP(3)
);

CREATE UNIQUE INDEX IF NOT EXISTS uk_merchant_plans_uuid       ON merchant_plans (uuid);
CREATE UNIQUE INDEX IF NOT EXISTS uk_merchant_plans_season_id  ON merchant_plans (season_id);
CREATE UNIQUE INDEX IF NOT EXISTS uk_merchant_plans_code       ON merchant_plans (code);
CREATE INDEX IF NOT EXISTS idx_merchant_plans_status           ON merchant_plans (status, sort);

COMMENT ON TABLE merchant_plans IS '商家套餐表（4 档阶梯定价）';
COMMENT ON COLUMN merchant_plans.code IS '套餐编码 basic=基础/advanced=进阶/scale=规模/enterprise=企业';
COMMENT ON COLUMN merchant_plans.min_seats IS '最少席位数';
COMMENT ON COLUMN merchant_plans.max_seats IS '最多席位数，0 表示不限';
COMMENT ON COLUMN merchant_plans.unit_price_year IS '年费单价（元/席位/年）';
COMMENT ON COLUMN merchant_plans.unit_price_month IS '月费单价（元/席位/月）';


-- ============================================================
-- 初始化 4 档套餐数据（按商业模式文档 L115-120）
-- ============================================================
INSERT INTO merchant_plans (uuid, season, season_id, code, name, sort, min_seats, max_seats, unit_price_year, unit_price_month, description, status, created_at)
VALUES
  (680770498303432700, 's1', 's1680770498303432700', 'basic',      '基础', 4, 1,  5,   90.00,  7.50, '首年免费，次年起 ¥90/个/年', 1, NOW()),
  (680770498303432701, 's1', 's1680770498303432701', 'advanced',   '进阶', 3, 6,  20,  180.00, 15.00, '¥15/个/月，¥180/个/年',    1, NOW()),
  (680770498303432702, 's1', 's1680770498303432702', 'scale',      '规模', 2, 21, 100, 120.00, 10.00, '¥10/个/月，¥120/个/年',    1, NOW()),
  (680770498303432703, 's1', 's1680770498303432703', 'enterprise', '企业', 1, 100, 0,   60.00,  5.00, '¥5/个/月，¥60/个/年',      1, NOW())
ON CONFLICT (code) DO NOTHING;
