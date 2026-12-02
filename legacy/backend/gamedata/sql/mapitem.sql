--
-- 表的结构 `bra_mapitem`
-- 储存地图道具的信息
--

DROP TABLE IF EXISTS bra_mapitem;
CREATE TABLE bra_mapitem (
  iid mediumint unsigned NOT NULL auto_increment,
  itm varchar(30) NOT NULL default '',
  itmk varchar(40) not null default '',
  itme int(10) unsigned NOT NULL DEFAULT '0',
  itms varchar(10) not null default '0',
  itmsk varchar(40) not null default '',
  pls tinyint unsigned not null default '0',
  
  PRIMARY KEY  (iid),
  INDEX IDX_PLS_IID (pls, iid)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
