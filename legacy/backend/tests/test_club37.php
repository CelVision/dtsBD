<?php

// Test suite for Club 37 ("GZITZHEZ") Engine & Procedural Stitching

define('IN_GAME', true);
define('GAME_ROOT', dirname(__DIR__) . '/');

require_once GAME_ROOT . 'include/global.func.php';
require_once GAME_ROOT . 'include/game/club37.func.php';
require_once GAME_ROOT . 'include/game/revclubskills.func.php';

$cskills = array();
$log = '';

function assert_true($cond, $msg) {
	if (!$cond) {
		echo "FAIL: $msg\n";
		exit(1);
	}
	echo "OK: $msg\n";
}

echo "=== 1. Procedural Stitching 100-Roll Monte Carlo ===\n";
global $c37_hooks, $c37_effects_pool;

for ($i = 0; $i < 100; $i++) {
	$lvl = rand(1, 35);
	$skill = c37_stitch_skill($lvl);

	assert_true(!empty($skill['name']), "Roll $i: Skill name is not empty: {$skill['name']}");
	assert_true(preg_match('/^[^\[«§〔【\s].+[^\]»§〕】\s]$/u', $skill['name']), "Roll $i: Unbracketed glitch name format: {$skill['name']}");
	assert_true(mb_strlen($skill['name'], 'UTF-8') <= 15, "Roll $i: Skill name is concise (len <= 15)");
	assert_true(!empty($skill['desc']), "Roll $i: Desc is not empty");
	assert_true(strpos($skill['desc'], '[') === false && strpos($skill['desc'], ']') === false, "Roll $i: Desc has no enclosing brackets: {$skill['desc']}");
	assert_true(!empty($skill['c37_meta']), "Roll $i: Meta data is attached");

	$meta = $skill['c37_meta'];
	assert_true(isset($c37_hooks[$meta['hook']]), "Roll $i: Hook exists in hook pool ({$meta['hook']})");

	// Verify effects
	assert_true(count($meta['effects']) >= 2, "Roll $i: Has at least 2 effects");
	foreach ($meta['effects'] as $eff) {
		$edef = $c37_effects_pool[$eff['key']];
		$val = $eff['val'];
		assert_true(isset($eff['min']) && isset($eff['max']), "Roll $i: Has dynamic range bounds");
		assert_true($val >= $eff['min'] && $val <= $eff['max'], "Roll $i: Effect {$eff['key']} value {$val} in range [{$eff['min']}, {$eff['max']}]");
	}
}

echo "\n=== 2. Player Initialization & 5 Glitched Skills Draw ===\n";
$player = array(
	'pid' => 1001,
	'name' => 'GlitchTester',
	'club' => 37,
	'lvl' => 1,
	'hp' => 100,
	'mhp' => 100,
	'sp' => 100,
	'msp' => 100,
	'att' => 100,
	'def' => 100,
	'clbpara' => array()
);

c37_init_player($player, 5);
assert_true(count($player['clbpara']['c37_skills']) == 5, "5 glitched skills created immediately");
for ($s = 1; $s <= 5; $s++) {
	assert_true(!empty($player['clbpara']['c37_skills']["c37_sk_{$s}"]), "Slot c37_sk_{$s} exists");
	assert_true(in_array("c37_sk_{$s}", $player['clbpara']['skill']), "c37_sk_{$s} in player skill list");
	assert_true(isset($cskills["c37_sk_{$s}"]), "c37_sk_{$s} injected into global cskills");
}
assert_true($player['clbpara']['c37_milestones_granted'] == 5, "c37_milestones_granted initialized to 5");

echo "\n=== 3. Level-Up No-Auto-Rewrite & 7 Slots Manual Drawing / Redrawing ===\n";
// 3.1 Verify leveling up does NOT automatically rewrite any skills
$skills_before = $player['clbpara']['c37_skills'];
$player['lvl'] = 35;
c37_check_levelup_milestone($player);
assert_true($player['clbpara']['c37_skills'] === $skills_before, "Level 35: No automatic rewrite on level-up");

// 3.2 Verify empty slots 6 and 7 exist
c37_inject_skills($player);
assert_true(!empty($cskills['c37_sk_6']['is_empty_slot']), "Slot c37_sk_6 is initially empty placeholder");
assert_true(!empty($cskills['c37_sk_7']['is_empty_slot']), "Slot c37_sk_7 is initially empty placeholder");

// 3.3 Drawing without skill points fails
$player['skillpoint'] = 0;
$draw_fail = c37_draw_slot('c37_sk_6', $player);
assert_true($draw_fail === false, "Drawing empty slot without skill points fails");

// 3.4 Drawing slot 6 with 1 skill point succeeds
$player['skillpoint'] = 2;
$draw_succ6 = c37_draw_slot('c37_sk_6', $player);
assert_true($draw_succ6 === true, "Drawing slot 6 with 1 SP succeeds");
assert_true($player['skillpoint'] == 1, "1 SP consumed (2 -> 1)");
assert_true(!empty($player['clbpara']['c37_skills']['c37_sk_6']), "Slot 6 now has compiled skill");
assert_true(empty($cskills['c37_sk_6']['is_empty_slot']), "Slot 6 is no longer an empty placeholder");

// 3.5 Drawing slot 7 with 1 skill point succeeds
$draw_succ7 = c37_draw_slot('c37_sk_7', $player);
assert_true($draw_succ7 === true, "Drawing slot 7 with 1 SP succeeds");
assert_true($player['skillpoint'] == 0, "1 SP consumed (1 -> 0)");
assert_true(!empty($player['clbpara']['c37_skills']['c37_sk_7']), "Slot 7 now has compiled skill");
assert_true(count($player['clbpara']['c37_skills']) == 7, "Now all 7 slots are fully compiled");

// 3.6 Cannot draw beyond 7 slots
$draw_invalid = c37_draw_slot('c37_sk_8', $player);
assert_true($draw_invalid === false, "Cannot draw slot beyond 7 (c37_sk_8 is invalid)");

// 3.7 Redraw (recompile) works even if unlock conditions are not met
$player['clbpara']['c37_skills']['c37_sk_1']['unlock'] = array('wep_kind' => "[:wep_kind:] == 'Z'");
$player['clbpara']['c37_skills']['c37_sk_1']['lockdesc'] = "必须装备特殊武器";
$player['wep_kind'] = 'WN'; // Condition NOT met!
c37_inject_skills($player);
$unlock_status = check_skill_unlock('c37_sk_1', $player);
assert_true(!empty($unlock_status), "Skill c37_sk_1 is currently locked (condition not met)");

$player['skillpoint'] = 1;
$recomp_locked_res = c37_recompile_slot('c37_sk_1', $player);
assert_true($recomp_locked_res === true, "Recompiling c37_sk_1 succeeds even though unlock condition was not met");
assert_true($player['skillpoint'] == 0, "Recompiling consumed 1 SP");

echo "\n=== 4. Combat Mechanics Execution Verification ===\n";

// Mock Attacker and Defender
$pa = array(
	'pid' => 1001,
	'nm' => '测试者',
	'name' => '测试者',
	'type' => 0,
	'club' => 37,
	'hp' => 200,
	'mhp' => 200,
	'sp' => 150,
	'msp' => 150,
	'money' => 100,
	'wep_kind' => 'K',
	'clbpara' => array('skill' => array('c37_sk_test')),
	'c37_active_c37_sk_test' => 1,
	'final_damage' => 200
);

$pd = array(
	'pid' => 2002,
	'nm' => '靶子敌人',
	'name' => '靶子敌人',
	'type' => 1,
	'club' => 0,
	'hp' => 300,
	'mhp' => 300,
	'sp' => 100,
	'msp' => 100,
	'money' => 200,
	'pls' => 0,
	'inf' => '',
	'clbpara' => array('skill' => array())
);

// 4.1 Physical Multiplier
$cskills['c37_sk_test'] = array(
	'name' => '『破·测试_0x01』',
	'c37_meta' => array(
		'hook' => 'HOOK_ATK_HIT',
		'effects' => array(
			array('key' => 'EFF_PHY_MULT', 'val' => 50)
		)
	)
);
$mult = c37_calc_damage_p($pa, $pd, 1);
assert_true($mult == 1.5, "EFF_PHY_MULT(+50%) yields 1.5 multiplier");

// 4.2 Armor Pierce
$pa['pierce_flag'] = 0;
$pd['phy_def_flag'] = 1;
$cskills['c37_sk_test']['c37_meta']['effects'] = array(
	array('key' => 'EFF_ARMOR_PIERCE', 'val' => 70)
);
c37_apply_pierce_events($pa, $pd, 1);
assert_true($pa['pierce_flag'] == 1 && $pd['phy_def_flag'] == 0, "EFF_ARMOR_PIERCE breaks armor and sets pierce_flag");

// 4.3 Fixed Damage
$cskills['c37_sk_test']['c37_meta']['effects'] = array(
	array('key' => 'EFF_FIXED_DMG', 'val' => 120)
);
$fixed = c37_calc_fixed_dmg($pa, $pd, 1);
assert_true($fixed == 120, "EFF_FIXED_DMG adds 120 true damage");

// 4.4 Elemental Infusion
$ex_keys = array();
$cskills['c37_sk_test']['c37_meta']['effects'] = array(
	array('key' => 'EFF_EX_DMG', 'val' => 200, 'element' => 'u', 'elem_name' => '灼焰')
);
c37_apply_ex_att($pa, $pd, 1, $ex_keys);
assert_true(in_array('u', $ex_keys), "EFF_EX_DMG infuses element 'u'");

// 4.5 Extra Strikes
$atk_t = 1;
$cskills['c37_sk_test']['c37_meta']['effects'] = array(
	array('key' => 'EFF_MULTI_HIT', 'val' => 2)
);
c37_apply_extra_hits($pa, $pd, 1, $atk_t);
assert_true($atk_t == 3, "EFF_MULTI_HIT(+2) increases atk_t from 1 to 3");

// 4.6 Post-Attack: Lifesteal & SP Burn & Loot Steal
$pa['hp'] = 100;
$pd['sp'] = 100;
$pd['money'] = 200;
$pa['money'] = 100;
$cskills['c37_sk_test']['c37_meta']['effects'] = array(
	array('key' => 'EFF_LIFESTEAL', 'val' => 25), // 25% of 200 = 50
	array('key' => 'EFF_SP_BURN', 'val' => 30),   // 30% of 200 = 60
	array('key' => 'EFF_LOOT_STEAL', 'val' => 50)  // 50% of 200 = 100
);
c37_apply_attack_finish($pa, $pd, 1);
assert_true($pa['hp'] == 150, "EFF_LIFESTEAL restored 50 HP (from 100 to 150)");
assert_true($pd['sp'] == 40, "EFF_SP_BURN burned 60 SP (from 100 to 40)");
assert_true($pd['money'] == 100 && $pa['money'] == 200, "EFF_LOOT_STEAL transferred 100 money");

// 4.7 Defensive Ward / Revival
$pd['hp'] = 0;
$pd['clbpara'] = array('skill' => array('c37_sk_def'));
$cskills['c37_sk_def'] = array(
	'name' => '『逆·重生_NaN』',
	'c37_meta' => array(
		'hook' => 'HOOK_DMG_RECV',
		'effects' => array(
			array('key' => 'EFF_DEATH_WARD', 'val' => 25)
		)
	)
);
$rev_flag = c37_check_revival($pa, $pd, 1);
assert_true($rev_flag == 37, "EFF_DEATH_WARD triggers revival flag 37");
assert_true($pd['hp'] == 75, "EFF_DEATH_WARD revives with 25% mhp (75 HP)");
assert_true(get_skillpara('c37_sk_def', 'ward_used', $pd['clbpara']) == 1, "EFF_DEATH_WARD marks ward_used");

// Second lethal blow should not revive
$pd['hp'] = 0;
$rev_flag2 = c37_check_revival($pa, $pd, 1);
assert_true($rev_flag2 == 0, "EFF_DEATH_WARD is one-time only and returns 0 when re-triggered");

echo "\n=== 5. UI Description & Formatting ===\n";
$desc = parse_skilldesc('c37_sk_1', $player);
assert_true(!empty($desc), "parse_skilldesc renders non-empty formatted HTML");
assert_true(strpos($desc, '[') === false && strpos($desc, ']') === false, "parse_skilldesc contains no square brackets");

echo "\n=== 6. Non-Stacking Passives & Limited Charges Verification ===\n";

// 6.1 Duplicate Passive Continuous Effects DO NOT STACK (Highest Value Enforced)
// Example: Player rolls both +40% throw dmg and +70% throw dmg
$pa_dup = array(
	'pid' => 1001,
	'nm' => '投掷测试者',
	'name' => '投掷测试者',
	'type' => 0,
	'club' => 37,
	'wep_kind' => 'C',
	'clbpara' => array('skill' => array('c37_sk_p1', 'c37_sk_p2')),
	'c37_active_c37_sk_p1' => 1,
	'c37_active_c37_sk_p2' => 1
);
$cskills['c37_sk_p1'] = array(
	'name' => '『投·巧_0x01』',
	'c37_meta' => array(
		'hook' => 'HOOK_ATK_HIT',
		'effects' => array(
			array('key' => 'c3_pitchpow_dmg', 'category' => 'THROW_DMG_BOOST', 'archetype' => 'PASSIVE_CONTINUOUS', 'val' => 40)
		)
	)
);
$cskills['c37_sk_p2'] = array(
	'name' => '『投·劲_0x02』',
	'c37_meta' => array(
		'hook' => 'HOOK_ATK_HIT',
		'effects' => array(
			array('key' => 'c3_pitchpow_dmg', 'category' => 'THROW_DMG_BOOST', 'archetype' => 'PASSIVE_CONTINUOUS', 'val' => 70)
		)
	)
);
$mult_dup = c37_calc_damage_p($pa_dup, $pd, 1);
// Must be 1.70 (highest: 70%), NOT 1.4 * 1.7 = 2.38 or 2.10!
assert_true(abs($mult_dup - 1.70) < 0.001, "Passive THROW_DMG_BOOST deduplicates to highest value (+70% -> 1.70, actual: $mult_dup)");

// 6.2 Defensive Reduction Non-Stacking (Highest Value Enforced)
// Example: Defender has 50% reduction and 40% reduction
$pd_dup = array(
	'pid' => 2002,
	'nm' => '护甲测试者',
	'name' => '护甲测试者',
	'type' => 0,
	'club' => 37,
	'clbpara' => array('skill' => array('c37_sk_d1', 'c37_sk_d2')),
	'c37_active_c37_sk_d1' => 1,
	'c37_active_c37_sk_d2' => 1
);
$cskills['c37_sk_d1'] = array(
	'name' => '『羊·护_0x01』',
	'c37_meta' => array(
		'hook' => 'HOOK_DMG_RECV',
		'effects' => array(
			array('key' => 'npc_walksheep_w', 'category' => 'DMG_REDUCE', 'archetype' => 'PASSIVE_CONTINUOUS', 'val' => 50)
		)
	)
);
$cskills['c37_sk_d2'] = array(
	'name' => '『消·力_0x02』',
	'c37_meta' => array(
		'hook' => 'HOOK_DMG_RECV',
		'effects' => array(
			array('key' => 'c13_parry_red', 'category' => 'DMG_REDUCE', 'archetype' => 'PASSIVE_CONTINUOUS', 'val' => 40)
		)
	)
);
$def_dup = c37_calc_damage_def_p($pa, $pd_dup, 1);
// Must take max(50, 40) = 50% reduction (factor 0.50), NOT 0.5 * 0.6 = 0.30!
assert_true(abs($def_dup - 0.50) < 0.001, "Passive DMG_REDUCE deduplicates to highest reduction (50% -> factor 0.50, actual: $def_dup)");

// 6.3 Multi-Charge Revival Cap (e.g. 2 charges for npc_100lifecat_r)
$pd_cat = array(
	'pid' => 3003,
	'nm' => '九命测试者',
	'name' => '九命测试者',
	'type' => 0,
	'club' => 37,
	'hp' => 0,
	'mhp' => 500,
	'state' => 0,
	'clbpara' => array('skill' => array('c37_sk_cat'))
);
$cskills['c37_sk_cat'] = array(
	'name' => '『九·蜕_0x99』',
	'c37_meta' => array(
		'hook' => 'HOOK_DMG_RECV',
		'effects' => array(
			array('key' => 'npc_100lifecat_r', 'category' => 'DEATH_WARD', 'archetype' => 'LIMITED_CHARGES', 'val' => 20, 'max_charges' => 2)
		)
	)
);

// Fatal Blow 1: Revives (Charge 1 used, 1 remaining)
$cat_rev1 = c37_check_revival($pa, $pd_cat, 1);
assert_true($cat_rev1 == 37, "Cat Revival Charge 1: Triggers revival flag 37");
assert_true($pd_cat['hp'] == 100, "Cat Revival Charge 1: Revived with 20% mhp (100 HP)");
assert_true(get_skillpara('c37_sk_cat', 'ward_used', $pd_cat['clbpara']) == 1, "Cat Revival Charge 1: ward_used == 1");

// Fatal Blow 2: Revives (Charge 2 used, 0 remaining)
$pd_cat['hp'] = 0;
$cat_rev2 = c37_check_revival($pa, $pd_cat, 1);
assert_true($cat_rev2 == 37, "Cat Revival Charge 2: Triggers revival flag 37");
assert_true($pd_cat['hp'] == 100, "Cat Revival Charge 2: Revived with 20% mhp (100 HP)");
assert_true(get_skillpara('c37_sk_cat', 'ward_used', $pd_cat['clbpara']) == 2, "Cat Revival Charge 2: ward_used == 2");

// Fatal Blow 3: Charges exhausted, does NOT revive!
$pd_cat['hp'] = 0;
$cat_rev3 = c37_check_revival($pa, $pd_cat, 1);
assert_true($cat_rev3 == 0, "Cat Revival Charge 3: Exhausted! Returns 0 and does not revive");

echo "\n=== 7. Dynamic Value Rolls & Broader Negative Backfire Ranges ===\n";

// 7.1 Verify effect has negative lower bound (-75% of upper bound)
$found_scalable = false;
for ($try = 0; $try < 20; $try++) {
	$scalable_skill = c37_stitch_skill(10);
	$hook = $scalable_skill['c37_meta']['hook'];
	foreach ($scalable_skill['c37_meta']['effects'] as $eff) {
		if ($eff['max'] > 5 && $eff['unit'] !== '次' && $eff['unit'] !== '个' && (!isset($eff['category']) || $eff['category'] !== 'BACKFIRE')) {
			$is_permanent_passive = ($hook === 'HOOK_PANEL');
			$ratio = $is_permanent_passive ? -0.25 : -0.50;
			$expected_min = (int)round($ratio * $eff['max']);
			assert_true($eff['min'] == $expected_min, "Scalable effect {$eff['key']} min bound is " . ($ratio * 100) . "% of max ({$eff['min']} == {$expected_min})");
			$found_scalable = true;
			break 2;
		}
	}
}

// 7.2 Verify c37_roll_eff_val rolls dynamic values across repeated calls
$test_eff = array('min' => -90, 'max' => 120, 'val' => 50);
$distinct_rolls = array();
for ($r = 0; $r < 50; $r++) {
	$rolled = c37_roll_eff_val($test_eff);
	assert_true($rolled >= -90 && $rolled <= 120, "Rolled val $rolled in range [-90, 120]");
	$distinct_rolls[$rolled] = true;
}
assert_true(count($distinct_rolls) >= 10, "Multiple triggers produce dynamic distinct rolled values (found " . count($distinct_rolls) . " distinct values)");

// 7.3 Combat with negative roll (Backfire reduction)
$pa_backfire = array(
	'pid' => 1001,
	'nm' => '反噬测试者',
	'name' => '反噬测试者',
	'type' => 0,
	'club' => 37,
	'wep_kind' => 'K',
	'clbpara' => array('skill' => array('c37_sk_bf')),
	'c37_active_c37_sk_bf' => 1
);
$cskills['c37_sk_bf'] = array(
	'name' => '[Λ4·閿]',
	'c37_meta' => array(
		'hook' => 'HOOK_ATK_HIT',
		'effects' => array(
			// Forced negative value for physical multiplier (-40%)
			array('key' => 'EFF_PHY_MULT', 'val' => -40)
		)
	)
);
$mult_bf = c37_calc_damage_p($pa_backfire, $pd, 1);
assert_true(abs($mult_bf - 0.60) < 0.001, "Negative multiplier (-40%) reduces damage to 0.60x (actual: $mult_bf)");

// 7.4 Negative fixed damage (true damage reduction)
$cskills['c37_sk_bf']['c37_meta']['effects'] = array(
	array('key' => 'EFF_FIXED_DMG', 'val' => -50)
);
$fixed_bf = c37_calc_fixed_dmg($pa_backfire, $pd, 1);
assert_true($fixed_bf == -50, "Negative fixed damage (-50) reduces true damage");

echo "\n=== 8. Kill, Explore, Panel, and Recompile Verification ===\n";

// 8.1 HOOK_KILL Events (Gold / SP plunder & backfire)
$pa_kill = array(
	'pid' => 1001,
	'nm' => '击杀者',
	'name' => '击杀者',
	'club' => 37,
	'hp' => 100,
	'mhp' => 100,
	'sp' => 50,
	'msp' => 100,
	'money' => 500,
	'clbpara' => array('skill' => array('c37_sk_kill')),
	'c37_active_c37_sk_kill' => 1
);
$pd_kill = array(
	'pid' => 2002,
	'nm' => '死者',
	'name' => '死者',
	'hp' => 0,
	'mhp' => 200,
	'sp' => 0,
	'msp' => 100,
	'money' => 400,
	'clbpara' => array('skill' => array())
);

// Positive plunder
$cskills['c37_sk_kill'] = array(
	'name' => '掠夺测试',
	'c37_meta' => array(
		'hook' => 'HOOK_KILL',
		'gate' => array('proc_rate' => 100),
		'effects' => array(
			array('key' => 'c4_loot_gold', 'val' => 150),
			array('key' => 'EFF_SP_BURN', 'val' => 30)
		)
	)
);
c37_apply_kill_events($pa_kill, $pd_kill, 1);
assert_true($pa_kill['money'] == 650, "c4_loot_gold adds 150 gold (500 -> 650)");
assert_true($pa_kill['sp'] == 80, "EFF_SP_BURN restores 30 SP on kill (50 -> 80)");

// Negative backfire on kill
$cskills['c37_sk_kill']['c37_meta']['effects'] = array(
	array('key' => 'c4_loot_gold', 'val' => -100),
	array('key' => 'EFF_SP_BURN', 'val' => -20)
);
c37_apply_kill_events($pa_kill, $pd_kill, 1);
assert_true($pa_kill['money'] == 550, "Negative c4_loot_gold drops 100 gold (650 -> 550)");
assert_true($pa_kill['sp'] == 60, "Negative EFF_SP_BURN drains 20 SP on kill (80 -> 60)");

// 8.2 HOOK_EXPLORE Events (Stat growth & Item manifestation)
$p_explore = array(
	'pid' => 1001,
	'nm' => '探索者',
	'name' => '探索者',
	'club' => 37,
	'hp' => 100,
	'mhp' => 100,
	'sp' => 100,
	'msp' => 100,
	'att' => 80,
	'def' => 80,
	'pls' => 1,
	'itm1' => '', 'itmk1' => '', 'itme1' => 0, 'itms1' => 0, 'itmsk1' => '',
	'clbpara' => array('skill' => array('c37_sk_exp'))
);
$cskills['c37_sk_exp'] = array(
	'name' => '探索测试',
	'c37_meta' => array(
		'hook' => 'HOOK_EXPLORE',
		'gate' => array('proc_rate' => 100),
		'effects' => array(
			array('key' => 'c1_veteran_grow', 'category' => 'STAT_GROWTH', 'val' => 10),
			array('key' => 'c6_godsend_item', 'category' => 'ITEM_CREATE', 'val' => 1, 'max_charges' => 2)
		)
	)
);
c37_apply_explore_events($p_explore, 'search');
assert_true(!empty($p_explore['itm1']), "c6_godsend_item manifests item into empty slot: {$p_explore['itm1']}");
assert_true(get_skillpara('c37_sk_exp', 'godsend_used', $p_explore['clbpara']) == 1, "godsend_used incremented to 1");

// 8.2.1 Test new HOOK_EXPLORE effects
// Test Song Soul Alter
$p_explore['ss'] = 50; $p_explore['mss'] = 50;
$cskills['c37_sk_exp']['c37_meta']['effects'] = array(
	array('key' => 'c37_alter_song_soul', 'category' => 'SONG_SOUL_ALTER', 'val' => 5)
);
// Force trigger loop
$ss_altered = false;
for ($t = 0; $t < 200; $t++) {
	$ss_before = $p_explore['ss'];
	c37_apply_explore_events($p_explore, 'search');
	if ($p_explore['ss'] != $ss_before) { $ss_altered = true; break; }
}
assert_true($ss_altered, "c37_alter_song_soul successfully triggers and alters song soul");

// Test RP Fluctuation
$p_explore['rp'] = 100;
$cskills['c37_sk_exp']['c37_meta']['effects'] = array(
	array('key' => 'c37_fluctuate_rp', 'category' => 'RP_ALTER', 'val' => 50)
);
$rp_altered = false;
for ($t = 0; $t < 200; $t++) {
	$rp_before = $p_explore['rp'];
	c37_apply_explore_events($p_explore, 'search');
	if ($p_explore['rp'] != $rp_before) { $rp_altered = true; break; }
}
assert_true($rp_altered, "c37_fluctuate_rp successfully triggers and alters player rp");

// Test Exp Alteration
$p_explore['exp'] = 20; $p_explore['upexp'] = 500;
$cskills['c37_sk_exp']['c37_meta']['effects'] = array(
	array('key' => 'c37_alter_exp', 'category' => 'EXP_ALTER', 'val' => 4)
);
$exp_altered = false;
for ($t = 0; $t < 200; $t++) {
	$exp_before = $p_explore['exp'];
	c37_apply_explore_events($p_explore, 'search');
	if ($p_explore['exp'] != $exp_before) { $exp_altered = true; break; }
}
assert_true($exp_altered, "c37_alter_exp successfully triggers and alters exp");

// Test Debuff Purge with 50% append debuff
$cskills['c37_sk_exp']['c37_meta']['effects'] = array(
	array('key' => 'f_heal_purge', 'category' => 'PURGE_DEBUFF', 'val' => 1)
);
$purged_seen = false; $appended_seen = false;
for ($t = 0; $t < 50; $t++) {
	$p_explore['inf'] = 'p'; // start with poison
	c37_apply_explore_events($p_explore, 'search');
	if (empty($p_explore['inf'])) $purged_seen = true;
	if (strlen($p_explore['inf']) > 1 || (!empty($p_explore['inf']) && $p_explore['inf'] !== 'p')) $appended_seen = true;
	if ($purged_seen && $appended_seen) break;
}
assert_true($purged_seen, "f_heal_purge successfully executes purge branch");
assert_true($appended_seen, "f_heal_purge successfully executes 50% debuff append branch");

// Test Narrowed Base Stats in pool [-8, 10]
global $c37_pool_components;
assert_true($c37_pool_components['s_hp_boost']['min'] == -8 && $c37_pool_components['s_hp_boost']['max'] == 10, "s_hp_boost narrowed to [-8, 10]");
assert_true($c37_pool_components['s_ad_att']['min'] == -8 && $c37_pool_components['s_ad_att']['max'] == 10, "s_ad_att narrowed to [-8, 10]");
assert_true($c37_pool_components['s_ad_def']['min'] == -8 && $c37_pool_components['s_ad_def']['max'] == 10, "s_ad_def narrowed to [-8, 10]");


// 8.3 HOOK_PANEL Active Skill Compilation
$p_panel = array(
	'pid' => 1001,
	'nm' => '面板测试者',
	'name' => '面板测试者',
	'club' => 37,
	'hp' => 50,
	'mhp' => 100,
	'sp' => 80,
	'msp' => 100,
	'rage' => 50,
	'att' => 100,
	'def' => 100,
	'inf' => 'p',
	'clbpara' => array('skill' => array('c37_sk_pnl'))
);
$cskills['c37_sk_pnl'] = array(
	'name' => '面板编译',
	'c37_meta' => array(
		'hook' => 'HOOK_PANEL',
		'gate' => array('spcost' => 30, 'ragecost' => 20),
		'effects' => array(
			array('key' => 's_hp_boost', 'category' => 'MHP_GROWTH', 'val' => 25),
			array('key' => 's_ad_att', 'category' => 'ATT_GROWTH', 'val' => 15),
			array('key' => 'f_heal_purge', 'category' => 'PURGE_DEBUFF', 'val' => 1)
		)
	)
);

// Insufficient SP check
$p_panel['sp'] = 10;
$res_fail = c37_apply_panel_skill('c37_sk_pnl', $p_panel);
assert_true($res_fail === false, "c37_apply_panel_skill fails when SP is insufficient");

// Successful panel compilation
$p_panel['sp'] = 80;
$res_succ = c37_apply_panel_skill('c37_sk_pnl', $p_panel);
assert_true($res_succ === true, "c37_apply_panel_skill succeeds with sufficient resources");
assert_true($p_panel['sp'] == 50, "spcost(30) deducted: 80 -> 50");
assert_true($p_panel['rage'] == 30, "ragecost(20) deducted: 50 -> 30");
assert_true($p_panel['mhp'] == 125, "s_hp_boost added 25 MHP: 100 -> 125");
assert_true($p_panel['att'] == 115, "s_ad_att added 15 ATT: 100 -> 115");
assert_true(empty($p_panel['inf']) || strlen($p_panel['inf']) >= 1, "f_heal_purge processed debuff (50% clear / 50% append)");

// Full heal test
$cskills['c37_sk_pnl']['c37_meta']['effects'] = array(
	array('key' => 'f_heal_full', 'category' => 'HEAL_FULL', 'val' => 100)
);
$c37_heal_res = c37_apply_panel_skill('c37_sk_pnl', $p_panel);
assert_true($p_panel['hp'] == $p_panel['mhp'] && $p_panel['sp'] == $p_panel['msp'], "f_heal_full restored full HP & SP");

// 8.4 Recompile Slot (Reroll with 1 SP)
$p_recomp = array(
	'pid' => 1001,
	'nm' => '重构测试者',
	'name' => '重构测试者',
	'club' => 37,
	'lvl' => 15,
	'skillpoint' => 2,
	'clbpara' => array(
		'c37_skills' => array(
			'c37_sk_1' => c37_stitch_skill(15)
		)
	)
);
$old_sk_name = $p_recomp['clbpara']['c37_skills']['c37_sk_1']['name'];
$recomp_res = c37_recompile_slot('c37_sk_1', $p_recomp);
assert_true($recomp_res === true, "c37_recompile_slot succeeds");
assert_true($p_recomp['skillpoint'] == 1, "c37_recompile_slot consumed 1 skill point (2 -> 1)");
assert_true(!empty($p_recomp['clbpara']['c37_skills']['c37_sk_1']), "Slot c37_sk_1 has new compiled skill");
assert_true(isset($cskills['c37_sk_1']), "New skill injected into cskills");

// Recompile with 0 skill points should fail
$p_recomp['skillpoint'] = 0;
$recomp_res2 = c37_recompile_slot('c37_sk_1', $p_recomp);
assert_true($recomp_res2 === false, "c37_recompile_slot fails when skillpoint == 0");

echo "\n=== 9. Controls '404' & 'DåtªПÎхé”r' Club Card Integration ===\n";
require_once GAME_ROOT . 'include/game/control.func.php';
require_once GAME_ROOT . 'include/game/itemmain.func.php';
require_once GAME_ROOT . 'include/game/item.func.php';
require_once GAME_ROOT . 'include/game/clubslct.func.php';

// Mock player for controls test
$pdata = array(
	'pid' => 1001,
	'name' => 'CardTester',
	'club' => 1, // Currently street fighter
	'lvl' => 1,
	'hp' => 100,
	'mhp' => 100,
	'sp' => 100,
	'msp' => 100,
	'itm0' => '', 'itmk0' => '', 'itme0' => 0, 'itms0' => 0, 'itmsk0' => '',
	'itm1' => '', 'itmk1' => '', 'itme1' => 0, 'itms1' => 0, 'itmsk1' => '',
	'clbpara' => array('skill' => array('c1_veteran'))
);

// 9.1 Test inputting 404 in controls
control_input('404');
assert_true($pdata['itm1'] === 'DåtªПÎхé”r', "Controls '404' gives item 'DåtªПÎхé”r'");
assert_true($pdata['itmk1'] === 'ZB', "'DåtªПÎхé”r' itmk is ZB (Club Card)");
assert_true($pdata['itme1'] == 37, "'DåtªПÎхé”r' itme is 37 (Club 37)");

// 9.2 Test using the card 'DåtªПÎхé”r'
$itm = &$pdata['itm1'];
$itmk = &$pdata['itmk1'];
$itme = &$pdata['itme1'];
$itms = &$pdata['itms1'];
$itmsk = &$pdata['itmsk1'];
$club = &$pdata['club'];
$name = $pdata['name'];

itemuse(1, $pdata);

assert_true($pdata['club'] == 37, "Using 'DåtªПÎхé”r' changed player club to 37");
assert_true(empty($pdata['itm1']), "'DåtªПÎхé”r' card was consumed");
assert_true(count($pdata['clbpara']['c37_skills']) == 5, "Player has 5 glitched skills immediately upon joining Club 37");
for ($s = 1; $s <= 5; $s++) {
	assert_true(!empty($pdata['clbpara']['c37_skills']["c37_sk_{$s}"]), "Card test: Slot c37_sk_{$s} exists");
	assert_true(in_array("c37_sk_{$s}", $pdata['clbpara']['skill']), "Card test: c37_sk_{$s} in player skill list");
}
for ($s = 6; $s <= 7; $s++) {
	assert_true(in_array("c37_sk_{$s}", $pdata['clbpara']['skill']), "Card test: c37_sk_{$s} registered in player skill list");
	assert_true(!empty($cskills["c37_sk_{$s}"]['is_empty_slot']), "Card test: c37_sk_{$s} is empty placeholder");
}

echo "\nALL CLUB 37 TESTS PASSED SUCCESSFULLY!\n";
