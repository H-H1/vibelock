-- ============================================================
-- VibeLock 商品 + 订单 + 支付 表结构（PostgreSQL 方言）
-- 责任人：黄延中  对应计划：Day 3-5（任务 #15-#32）
-- ============================================================
--
-- 【SeasonID 设计约定】（与 users 表保持一致）
--
--   每张业务表都包含三列：
--     uuid        BIGINT       -- Snowflake 全局唯一 ID（对外暴露的数值标识）
--     season      VARCHAR(2)   -- 实体前缀标识，用于区分类型
--     season_id   VARCHAR(32)  -- = season || uuid::text，对外暴露的主键字符串
--
--   前缀分配（2 字符，剥离后剩余部分即为 uuid）：
--     s1  → 用户      （user.SeasonDefault，已在 001 中定义）
--     s1  → 商品
--     s1  → 安装包（package）
--     s1  → 订单
--     s1  → 支付（paYment）
--
--   后端从 JWT 取出 userSeasonID（如 "s17456231890456781234""）后：
--     seasonID := c.GetString("userSeasonID")        // "s17456231890456781234"
--     uuid, _  := strconv.ParseInt(seasonID[2:], 10, 64)  // 7456231890456781234
--
--   商品/订单同理：seasonID[2:] 即为 uuid，可直接用于查询或日志。
--
-- 【关联约定】
--   不使用外键约束（与 001 一致），关联关系在应用层维护。
--   跨表引用统一使用 season_id（VARCHAR(32)），不暴露内部 id。
-- ============================================================


-- ============================================================
-- 一、商品表 products
-- ============================================================
CREATE TABLE IF NOT EXISTS products (
  id                    BIGINT         GENERATED ALWAYS AS IDENTITY PRIMARY KEY,  -- 内部主键，绝不对外暴露
  uuid                  BIGINT         NOT NULL,                -- Snowflake ID（对外数值标识）
  season                VARCHAR(2)     NOT NULL DEFAULT 's1',   -- 商品前缀标识
  season_id             VARCHAR(32)    NOT NULL,                -- 商品赛季ID = season + uuid，如 p17456231890456781234

  -- 归属商家（引用 users.season_id，前缀 s1）
  merchant_season_id    VARCHAR(32)    NOT NULL,                -- 发布商品的商家

  -- 基本信息
  name                  VARCHAR(128)   NOT NULL,                -- 商品名称
  subtitle              VARCHAR(255),                           -- 副标题/一句话描述
  description           TEXT,                                   -- 商品详情（富文本/Markdown）
  category              VARCHAR(32)    NOT NULL DEFAULT 'other',-- 分类：efficiency/data/ai/office/other
  tags                  JSONB,                                  -- 标签数组，如 ["重命名","批量"]
  cover_image           VARCHAR(255),                           -- 封面图 URL
  images                JSONB,                                  -- 详情图 URL 数组
  system_requirements   TEXT,                                   -- 系统要求
  changelog             TEXT,                                   -- 更新日志（汇总，最新版本在最前）

  -- 定价与授权（下单时快照到 orders 表，避免商品改价影响历史订单）
  price                 DECIMAL(12,2)  NOT NULL DEFAULT 0,      -- 售价（元）
  license_type          SMALLINT       NOT NULL DEFAULT 1,      -- 1-永久 2-按年 3-按月
  license_duration_days INT,                                    -- 授权时长（天），永久为 NULL
  max_devices           INT            NOT NULL DEFAULT 1,      -- 绑定设备数上限
  renewal_price         DECIMAL(12,2),                          -- 续费价（NULL 表示不支持续费）

  -- 统计字段（异步更新，非实时强一致）
  sales_count           INT            NOT NULL DEFAULT 0,      -- 销量
  rating                DECIMAL(3,2)   NOT NULL DEFAULT 0,      -- 平均评分 0.00-5.00
  review_count          INT            NOT NULL DEFAULT 0,      -- 评价数

  -- 状态：0-草稿 1-待审核 2-已上架 3-已下架 4-已封禁
  status                SMALLINT       NOT NULL DEFAULT 0,
  sort_weight           INT            NOT NULL DEFAULT 0,      -- 排序权重（越大越靠前）

  created_at            TIMESTAMP(3)   NOT NULL,
  updated_at            TIMESTAMP(3),
  deleted_at            TIMESTAMP(3)                              -- 软删除
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_products_uuid      ON products (uuid);
CREATE UNIQUE INDEX IF NOT EXISTS uk_products_season_id ON products (season_id);
CREATE INDEX IF NOT EXISTS idx_products_merchant        ON products (merchant_season_id, status);
CREATE INDEX IF NOT EXISTS idx_products_category        ON products (category, status, sort_weight);
CREATE INDEX IF NOT EXISTS idx_products_created         ON products (created_at);
COMMENT ON TABLE products IS '商品表';
COMMENT ON COLUMN products.season      IS '前缀标识 s1=商品';
COMMENT ON COLUMN products.season_id   IS 's1 + Snowflake，对外主键，剥离前2字符即为 uuid';
COMMENT ON COLUMN products.license_type IS '1-永久 2-按年 3-按月';


-- ============================================================
-- 二、安装包表 product_packages
--     一个商品可对应多个版本的安装包，仅最新版本对外下载
-- ============================================================
CREATE TABLE IF NOT EXISTS product_packages (
  id                    BIGINT         GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  uuid                  BIGINT         NOT NULL,
  season                VARCHAR(2)     NOT NULL DEFAULT 's1',   -- 安装包前缀
  season_id             VARCHAR(32)    NOT NULL,                -- k1 + Snowflake

  product_season_id     VARCHAR(32)    NOT NULL,                -- 所属商品（引用 products.season_id，前缀 p1）
  version               VARCHAR(32)    NOT NULL,                -- 版本号，如 2.1.0
  file_path             VARCHAR(512)   NOT NULL,                -- 存储路径（OSS/本地相对路径）
  file_size             BIGINT         NOT NULL DEFAULT 0,      -- 文件大小（字节）
  checksum              VARCHAR(64)    NOT NULL,                -- SHA-256 校验和
  changelog             TEXT,                                    -- 该版本更新日志
  download_count        INT            NOT NULL DEFAULT 0,      -- 下载次数

  -- 状态：0-正常 1-已弃用 2-已删除
  status                SMALLINT       NOT NULL DEFAULT 0,
  is_latest             BOOLEAN        NOT NULL DEFAULT FALSE,  -- 是否为当前商品的最新版本

  created_at            TIMESTAMP(3)   NOT NULL,
  updated_at            TIMESTAMP(3)
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_packages_uuid        ON product_packages (uuid);
CREATE UNIQUE INDEX IF NOT EXISTS uk_packages_season_id   ON product_packages (season_id);
CREATE UNIQUE INDEX IF NOT EXISTS uk_packages_product_ver ON product_packages (product_season_id, version);
CREATE INDEX IF NOT EXISTS idx_packages_product           ON product_packages (product_season_id, status, is_latest);
COMMENT ON TABLE product_packages IS '安装包表';
COMMENT ON COLUMN product_packages.season    IS '前缀标识 s1=安装包';
COMMENT ON COLUMN product_packages.season_id IS 's1 + Snowflake，剥离前2字符即为 uuid';


-- ============================================================
-- 三、订单表 orders
--     下单时快照商品关键信息，避免商品改价/下架影响历史订单
-- ============================================================
CREATE TABLE IF NOT EXISTS orders (
  id                    BIGINT         GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  uuid                  BIGINT         NOT NULL,
  season                VARCHAR(2)     NOT NULL DEFAULT 's1',   -- 订单前缀
  season_id             VARCHAR(32)    NOT NULL,                -- o1 + Snowflake

  -- 关联实体（均使用 season_id，不暴露内部 id）
  product_season_id     VARCHAR(32)    NOT NULL,                -- 商品（前缀 p1）
  merchant_season_id    VARCHAR(32)    NOT NULL,                -- 商家（前缀 s1）
  buyer_season_id       VARCHAR(32)    NOT NULL,                -- 买家（前缀 s1）

  -- 商品快照（下单时刻的商品信息，订单不可变）
  product_name          VARCHAR(128)   NOT NULL,                -- 商品名称快照
  product_cover         VARCHAR(255),                           -- 商品封面快照
  unit_price            DECIMAL(12,2)  NOT NULL,                -- 单价快照
  quantity              INT            NOT NULL DEFAULT 1,      -- 购买数量
  total_amount          DECIMAL(12,2)  NOT NULL,                -- 实付总额 = unit_price * quantity

  -- 授权快照
  license_type          SMALLINT       NOT NULL,                -- 1-永久 2-按年 3-按月（快照）
  license_duration_days INT,                                    -- 授权时长（天，快照）
  max_devices           INT            NOT NULL DEFAULT 1,      -- 绑定设备数（快照）

  -- 状态：0-待支付 1-已支付 2-已激活 3-已过期 4-已退款 5-已取消
  status                SMALLINT       NOT NULL DEFAULT 0,

  -- 时间节点
  paid_at               TIMESTAMP(3),                           -- 支付时间
  license_expires_at    TIMESTAMP(3),                           -- 授权到期时间（支付后计算）
  cancelled_at          TIMESTAMP(3),                           -- 取消时间
  refunded_at           TIMESTAMP(3),                           -- 退款时间

  -- 续费关联：如果是续费订单，指向原订单
  renew_from_order_id   VARCHAR(32),                             -- 续费自哪笔订单（前缀 o1）

  -- 支付方式快照（冗余，方便列表展示无需 join payments）
  payment_method        VARCHAR(20),                            -- wechat/alipay/mock

  created_at            TIMESTAMP(3)   NOT NULL,
  updated_at            TIMESTAMP(3),
  deleted_at            TIMESTAMP(3)
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_orders_uuid      ON orders (uuid);
CREATE UNIQUE INDEX IF NOT EXISTS uk_orders_season_id ON orders (season_id);
CREATE INDEX IF NOT EXISTS idx_orders_buyer           ON orders (buyer_season_id, status, created_at);
CREATE INDEX IF NOT EXISTS idx_orders_merchant        ON orders (merchant_season_id, status, created_at);
CREATE INDEX IF NOT EXISTS idx_orders_product         ON orders (product_season_id, created_at);
CREATE INDEX IF NOT EXISTS idx_orders_renew_from      ON orders (renew_from_order_id);
COMMENT ON TABLE orders IS '订单表';
COMMENT ON COLUMN orders.season      IS '前缀标识 s1=订单';
COMMENT ON COLUMN orders.season_id   IS 's1 + Snowflake，剥离前2字符即为 uuid';
COMMENT ON COLUMN orders.status      IS '0-待支付 1-已支付 2-已激活 3-已过期 4-已退款 5-已取消';


-- ============================================================
-- 四、支付记录表 payments
--     一笔订单可能有多条支付记录（失败重试），仅一条成功
-- ============================================================
CREATE TABLE IF NOT EXISTS payments (
  id                    BIGINT         GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  uuid                  BIGINT         NOT NULL,
  season                VARCHAR(2)     NOT NULL DEFAULT 's1',   -- 支付前缀
  season_id             VARCHAR(32)    NOT NULL,                -- y1 + Snowflake

  -- 关联实体
  order_season_id       VARCHAR(32)    NOT NULL,                -- 订单（前缀 o1）
  buyer_season_id       VARCHAR(32)    NOT NULL,                -- 买家（前缀 s1）
  merchant_season_id    VARCHAR(32)    NOT NULL,                -- 商家（前缀 s1）

  -- 金额
  amount                DECIMAL(12,2)  NOT NULL,                -- 支付金额

  -- 支付方式：wechat/alipay/mock
  method                VARCHAR(20)    NOT NULL DEFAULT 'mock',

  -- 状态：0-待支付 1-已支付 2-失败 3-已退款
  status                SMALLINT       NOT NULL DEFAULT 0,

  -- 第三方流水号（模拟支付时由后端生成）
  transaction_id        VARCHAR(64),                             -- 第三方交易号
  callback_payload      TEXT,                                    -- 回调原始报文（留存对账）

  paid_at               TIMESTAMP(3),                           -- 支付成功时间
  refunded_at           TIMESTAMP(3),                           -- 退款时间
  refund_reason         VARCHAR(255),                           -- 退款原因

  created_at            TIMESTAMP(3)   NOT NULL,
  updated_at            TIMESTAMP(3)
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_payments_uuid        ON payments (uuid);
CREATE UNIQUE INDEX IF NOT EXISTS uk_payments_season_id   ON payments (season_id);
CREATE UNIQUE INDEX IF NOT EXISTS uk_payments_transaction ON payments (transaction_id) WHERE transaction_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_payments_order             ON payments (order_season_id, status);
CREATE INDEX IF NOT EXISTS idx_payments_buyer             ON payments (buyer_season_id, status, created_at);
CREATE INDEX IF NOT EXISTS idx_payments_merchant          ON payments (merchant_season_id, status, created_at);
COMMENT ON TABLE payments IS '支付记录表';
COMMENT ON COLUMN payments.season      IS '前缀标识 y1=支付';
COMMENT ON COLUMN payments.season_id   IS 's1 + Snowflake，剥离前2字符即为 uuid';
COMMENT ON COLUMN payments.status      IS '0-待支付 1-已支付 2-失败 3-已退款';
