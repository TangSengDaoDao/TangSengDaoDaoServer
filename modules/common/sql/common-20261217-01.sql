-- +migrate Up

ALTER TABLE `app_version` ADD COLUMN `creator_uid` varchar(40) not null DEFAULT '' COMMENT '创建该版本记录的用户 UID';
