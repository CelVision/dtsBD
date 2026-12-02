--
-- M4.5.5 Normalized Player Table Schema (`v4_clean`) — 46 Columns (40 Scalar + 6 JSON)
-- Keeps ` bra_players` prefix convention for `str_replace(' bra_', ' '.$tablepre, $sql)`.
-- Canonical serializer/deserializer: `NMForce\PHPDTS\Engine\Persistence\PlayerRowCodec`.
--

DROP TABLE IF EXISTS bra_players;
CREATE TABLE bra_players (
  -- ── 40 Indexed / Hot Scalar Columns ──
  pid smallint(5) unsigned NOT NULL AUTO_INCREMENT,
  type tinyint(4) NOT NULL DEFAULT '0',
  name char(40) NOT NULL DEFAULT '',
  pass char(32) NOT NULL DEFAULT '',
  ip char(15) NOT NULL DEFAULT '',
  gd char(1) NOT NULL DEFAULT 'm',
  race char(32) NOT NULL DEFAULT '0',
  sNo smallint(5) unsigned NOT NULL DEFAULT '0',
  icon varchar(255) NOT NULL DEFAULT '0',
  club tinyint(3) unsigned NOT NULL DEFAULT '0',
  endtime int(10) unsigned NOT NULL DEFAULT '0',
  validtime int(10) unsigned NOT NULL DEFAULT '0',
  deathtime int(10) unsigned NOT NULL DEFAULT '0',
  cmdnum int(10) unsigned NOT NULL DEFAULT '0',
  horizon tinyint(3) unsigned NOT NULL DEFAULT '0',
  action char(12) NOT NULL DEFAULT '',
  bid smallint(5) unsigned NOT NULL DEFAULT '0',
  hp int(10) unsigned NOT NULL DEFAULT '0',
  mhp int(10) unsigned NOT NULL DEFAULT '0',
  sp int(10) unsigned NOT NULL DEFAULT '0',
  msp int(10) unsigned NOT NULL DEFAULT '0',
  ss int(10) unsigned NOT NULL DEFAULT '0',
  mss int(10) unsigned NOT NULL DEFAULT '0',
  att int(10) unsigned NOT NULL DEFAULT '0',
  def int(10) unsigned NOT NULL DEFAULT '0',
  pgroup tinyint(3) unsigned NOT NULL DEFAULT '0',
  pls tinyint(3) unsigned NOT NULL DEFAULT '0',
  lvl tinyint(3) unsigned NOT NULL DEFAULT '0',
  exp smallint(5) unsigned NOT NULL DEFAULT '0',
  money int(10) unsigned NOT NULL DEFAULT '0',
  rp int(10) NOT NULL DEFAULT '0',
  inf char(10) NOT NULL DEFAULT '',
  rage tinyint(3) unsigned NOT NULL DEFAULT '0',
  pose tinyint(1) unsigned NOT NULL DEFAULT '0',
  tactic tinyint(1) unsigned NOT NULL DEFAULT '0',
  killnum smallint(5) unsigned NOT NULL DEFAULT '0',
  state tinyint(3) unsigned NOT NULL DEFAULT '0',
  teamID char(40) NOT NULL DEFAULT '',
  cdtime int(10) unsigned NOT NULL DEFAULT '0',
  skillpoint smallint(5) unsigned NOT NULL DEFAULT '0',

  -- ── 6 Structured JSON Document Columns ──
  -- 1. Skill/dialogue/gacha/club37 parameters (ClbParaBag)
  clbpara json DEFAULT NULL,
  -- 2. All 14 equip/bag slots (70 v3 cols folded: wep, wep2, arb, arh, ara, arf, art, itm0..itm6)
  slots_json json DEFAULT NULL,
  -- 3. Title/nick buffers (nick, nicks)
  nicks_json json DEFAULT NULL,
  -- 4. Overflow backpack state (getitem, itembag, itmnum, itmnumlimit)
  bag_json json DEFAULT NULL,
  -- 5. Active opaque status flags (statusa, clbstatusa, nikstatusa, nikstatuse, flare, element0..5)
  status_json json DEFAULT NULL,
  -- 6. Proficiencies & secondary metadata (wp..wf, skills, cdsec, cdmsec, teamPass, teamIcon)
  prof_json json DEFAULT NULL,

  PRIMARY KEY (pid),
  INDEX TYPE (type, sNo),
  INDEX NAME (name, type),
  INDEX PLS_HP (pls, hp),
  INDEX TEAM (teamID)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
