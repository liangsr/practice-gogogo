CREATE SCHEMA IF NOT EXISTS business;
CREATE SCHEMA IF NOT EXISTS config;
CREATE SCHEMA IF NOT EXISTS log;

CREATE TABLE IF NOT EXISTS business.user(
    id SERIAL PRIMARY KEY,
    username VARCHAR(20) NOT NULL UNIQUE,
    password VARCHAR(60) NOT NULL,
    real_name VARCHAR(50) NOT NULL,
    position VARCHAR(50) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 添加注释
COMMENT ON TABLE business.user IS '用户表';
COMMENT ON COLUMN business.user.username IS '登录用户名';
COMMENT ON COLUMN business.user.password IS '密码';
COMMENT ON COLUMN business.user.real_name IS '真实姓名';
COMMENT ON COLUMN business.user.position IS '职位/岗位';
COMMENT ON COLUMN business.user.created_at IS '创建时间';
COMMENT ON COLUMN business.user.updated_at IS '更新时间';