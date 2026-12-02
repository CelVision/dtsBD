-- M4.5.5 Migration Template: Legacy 161-col `v3_compat` (`acbra3_players`) -> 46-col `v4_clean`
-- Requires MySQL 5.7+ (JSON_OBJECT support). Uses staged table creation for safe offline verification.
-- Replace `acbra3_` with your room/table prefix before running on a room table (e.g. `acbra3_s1_`).

SET NAMES utf8mb4;

DROP TABLE IF EXISTS `acbra3_players_v4`;
CREATE TABLE `acbra3_players_v4` (
  `pid` smallint(5) unsigned NOT NULL AUTO_INCREMENT,
  `type` tinyint(4) NOT NULL DEFAULT '0',
  `name` char(40) NOT NULL DEFAULT '',
  `pass` char(32) NOT NULL DEFAULT '',
  `ip` char(15) NOT NULL DEFAULT '',
  `gd` char(1) NOT NULL DEFAULT 'm',
  `race` char(32) NOT NULL DEFAULT '0',
  `sNo` smallint(5) unsigned NOT NULL DEFAULT '0',
  `icon` varchar(255) NOT NULL DEFAULT '0',
  `club` tinyint(3) unsigned NOT NULL DEFAULT '0',
  `endtime` int(10) unsigned NOT NULL DEFAULT '0',
  `validtime` int(10) unsigned NOT NULL DEFAULT '0',
  `deathtime` int(10) unsigned NOT NULL DEFAULT '0',
  `cmdnum` int(10) unsigned NOT NULL DEFAULT '0',
  `horizon` tinyint(3) unsigned NOT NULL DEFAULT '0',
  `action` char(12) NOT NULL DEFAULT '',
  `bid` smallint(5) unsigned NOT NULL DEFAULT '0',
  `hp` int(10) unsigned NOT NULL DEFAULT '0',
  `mhp` int(10) unsigned NOT NULL DEFAULT '0',
  `sp` int(10) unsigned NOT NULL DEFAULT '0',
  `msp` int(10) unsigned NOT NULL DEFAULT '0',
  `ss` int(10) unsigned NOT NULL DEFAULT '0',
  `mss` int(10) unsigned NOT NULL DEFAULT '0',
  `att` int(10) unsigned NOT NULL DEFAULT '0',
  `def` int(10) unsigned NOT NULL DEFAULT '0',
  `pgroup` tinyint(3) unsigned NOT NULL DEFAULT '0',
  `pls` tinyint(3) unsigned NOT NULL DEFAULT '0',
  `lvl` tinyint(3) unsigned NOT NULL DEFAULT '0',
  `exp` smallint(5) unsigned NOT NULL DEFAULT '0',
  `money` int(10) unsigned NOT NULL DEFAULT '0',
  `rp` int(10) NOT NULL DEFAULT '0',
  `inf` char(10) NOT NULL DEFAULT '',
  `rage` tinyint(3) unsigned NOT NULL DEFAULT '0',
  `pose` tinyint(1) unsigned NOT NULL DEFAULT '0',
  `tactic` tinyint(1) unsigned NOT NULL DEFAULT '0',
  `killnum` smallint(5) unsigned NOT NULL DEFAULT '0',
  `state` tinyint(3) unsigned NOT NULL DEFAULT '0',
  `teamID` char(40) NOT NULL DEFAULT '',
  `cdtime` int(10) unsigned NOT NULL DEFAULT '0',
  `skillpoint` smallint(5) unsigned NOT NULL DEFAULT '0',
  `clbpara` json DEFAULT NULL,
  `slots_json` json DEFAULT NULL,
  `nicks_json` json DEFAULT NULL,
  `bag_json` json DEFAULT NULL,
  `status_json` json DEFAULT NULL,
  `prof_json` json DEFAULT NULL,
  PRIMARY KEY (`pid`),
  KEY `TYPE` (`type`,`sNo`),
  KEY `NAME` (`name`,`type`),
  KEY `PLS_HP` (`pls`,`hp`),
  KEY `TEAM` (`teamID`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

INSERT INTO `acbra3_players_v4` (
  `pid`, `type`, `name`, `pass`, `ip`, `gd`, `race`, `sNo`, `icon`, `club`,
  `endtime`, `validtime`, `deathtime`, `cmdnum`, `horizon`, `action`, `bid`,
  `hp`, `mhp`, `sp`, `msp`, `ss`, `mss`, `att`, `def`, `pgroup`, `pls`, `lvl`, `exp`,
  `money`, `rp`, `inf`, `rage`, `pose`, `tactic`, `killnum`, `state`, `teamID`, `cdtime`, `skillpoint`,
  `clbpara`, `slots_json`, `nicks_json`, `bag_json`, `status_json`, `prof_json`
)
SELECT
  `pid`, `type`, `name`, `pass`, `ip`, `gd`, `race`, `sNo`, `icon`, `club`,
  `endtime`, `validtime`, `deathtime`, `cmdnum`, `horizon`, `action`, `bid`,
  `hp`, `mhp`, `sp`, `msp`, `ss`, `mss`, `att`, `def`, `pgroup`, `pls`, `lvl`, `exp`,
  `money`, `rp`, `inf`, `rage`, `pose`, `tactic`, `killnum`, `state`, `teamID`, `cdtime`, `skillpoint`,
  CASE WHEN JSON_VALID(`clbpara`) THEN CAST(`clbpara` AS JSON) ELSE JSON_ARRAY() END,
  JSON_OBJECT(
    'wep',  JSON_OBJECT('itm', `wep`,  'itmk', `wepk`,  'itme', `wepe`,  'itms', `weps`,  'itmsk', `wepsk`),
    'wep2', JSON_OBJECT('itm', `wep2`, 'itmk', `wep2k`, 'itme', `wep2e`, 'itms', `wep2s`, 'itmsk', `wep2sk`),
    'arb',  JSON_OBJECT('itm', `arb`,  'itmk', `arbk`,  'itme', `arbe`,  'itms', `arbs`,  'itmsk', `arbsk`),
    'arh',  JSON_OBJECT('itm', `arh`,  'itmk', `arhk`,  'itme', `arhe`,  'itms', `arhs`,  'itmsk', `arhsk`),
    'ara',  JSON_OBJECT('itm', `ara`,  'itmk', `arak`,  'itme', `arae`,  'itms', `aras`,  'itmsk', `arask`),
    'arf',  JSON_OBJECT('itm', `arf`,  'itmk', `arfk`,  'itme', `arfe`,  'itms', `arfs`,  'itmsk', `arfsk`),
    'art',  JSON_OBJECT('itm', `art`,  'itmk', `artk`,  'itme', `arte`,  'itms', `arts`,  'itmsk', `artsk`),
    'itm0', JSON_OBJECT('itm', `itm0`, 'itmk', `itmk0`, 'itme', `itme0`, 'itms', `itms0`, 'itmsk', `itmsk0`),
    'itm1', JSON_OBJECT('itm', `itm1`, 'itmk', `itmk1`, 'itme', `itme1`, 'itms', `itms1`, 'itmsk', `itmsk1`),
    'itm2', JSON_OBJECT('itm', `itm2`, 'itmk', `itmk2`, 'itme', `itme2`, 'itms', `itms2`, 'itmsk', `itmsk2`),
    'itm3', JSON_OBJECT('itm', `itm3`, 'itmk', `itmk3`, 'itme', `itme3`, 'itms', `itms3`, 'itmsk', `itmsk3`),
    'itm4', JSON_OBJECT('itm', `itm4`, 'itmk', `itmk4`, 'itme', `itme4`, 'itms', `itms4`, 'itmsk', `itmsk4`),
    'itm5', JSON_OBJECT('itm', `itm5`, 'itmk', `itmk5`, 'itme', `itme5`, 'itms', `itms5`, 'itmsk', `itmsk5`),
    'itm6', JSON_OBJECT('itm', `itm6`, 'itmk', `itmk6`, 'itme', `itme6`, 'itms', `itms6`, 'itmsk', `itmsk6`)
  ),
  JSON_OBJECT('nick', `nick`, 'nicks', `nicks`),
  JSON_OBJECT('getitem', `getitem`, 'itembag', `itembag`, 'itmnum', `itmnum`, 'itmnumlimit', `itmnumlimit`),
  JSON_OBJECT('statusa', `statusa`, 'clbstatusa', `clbstatusa`, 'nikstatusa', `nikstatusa`, 'nikstatuse', `nikstatuse`, 'flare', `flare`,
              'element0', `element0`, 'element1', `element1`, 'element2', `element2`, 'element3', `element3`, 'element4', `element4`, 'element5', `element5`),
  JSON_OBJECT('wp', `wp`, 'wk', `wk`, 'wg', `wg`, 'wc', `wc`, 'wd', `wd`, 'wf', `wf`,
              'skills', `skills`, 'cdsec', `cdsec`, 'cdmsec', `cdmsec`, 'teamPass', `teamPass`, 'teamIcon', `teamIcon`)
FROM `acbra3_players`;

-- Verify row counts before atomic cutover:
-- SELECT COUNT(*) FROM `acbra3_players`; SELECT COUNT(*) FROM `acbra3_players_v4`;
-- RENAME TABLE `acbra3_players` TO `acbra3_players_v3_bak`, `acbra3_players_v4` TO `acbra3_players`;
