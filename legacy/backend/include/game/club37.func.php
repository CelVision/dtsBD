<?php

if (!defined('IN_GAME')) {
	exit('Access Denied');
}

# Club 37 ("GZITZHEZ") Core Engine & Procedural Stitching System
# Implements TMTRAINER-style dynamic skill synthesis drawing from real in-game skills,
# condition gates, unstackable continuous passives, and 7-level milestone progression.

require_once dirname(__FILE__) . '/club37_pool.config.php';
require_once dirname(__FILE__) . '/club37_glitch_dict.config.php';

# -----------------------------------------------------------------------------
# Procedural Skill Stitching Engine
# -----------------------------------------------------------------------------

/**
 * Procedurally stitches a skill by drawing 1 Hook, 1 Gate, and 2-3 randomized Effects from the pool.
 * 
 * @param int $lvl Player level, used for scaling roll bounds and effect counts.
 * @return array Assembled skill structure ready for $cskills and persistence.
 */
function c37_stitch_skill($lvl = 1)
{
	global $c37_hooks, $c37_pool_components, $c37_backfire_pool, $c37_wepk_names, $c37_glitch_tags;

	// 1. Draw Trigger Hook
	$hook_candidates = array_keys($c37_hooks);
	$hook_id = $hook_candidates[array_rand($hook_candidates)];
	$hook_info = $c37_hooks[$hook_id];

	// 2. Draw Condition Gate
	$gate = array();

	// Weapon restriction
	$wep_roll = rand(1, 100);
	if ($wep_roll <= 45) {
		$gate['wepk_type'] = 'none'; // Unrestricted
		$gate['wepk'] = array();
	} elseif ($wep_roll <= 80) {
		$gate['wepk_type'] = 'single';
		$kinds = array_keys($c37_wepk_names);
		$gate['wepk'] = array($kinds[array_rand($kinds)]);
	} else {
		$gate['wepk_type'] = 'dual';
		$kinds = array_keys($c37_wepk_names);
		shuffle($kinds);
		$gate['wepk'] = array($kinds[0], $kinds[1]);
	}

	// Cost and Proc Rate
	if ($hook_id == 'HOOK_ATK_CMD') {
		// Active battle command requires rage or sp cost; 100% activation when chosen
		$gate['proc_rate'] = 100;
		if (rand(1, 100) <= 65) {
			$gate['ragecost'] = rand(15, 35);
			$gate['spcost'] = 0;
		} else {
			$gate['ragecost'] = 0;
			$gate['spcost'] = rand(25, 60);
		}
	} elseif ($hook_id == 'HOOK_PANEL') {
		// Panel active skill is unified to compile with 1 skillpoint, no extra rage/sp or crisis gate
		$gate['proc_rate'] = 100;
		$gate['ragecost'] = 0;
		$gate['spcost'] = 0;
	} else {
		// Passive hooks roll proc probability
		$gate['proc_rate'] = rand(25, 60);
		$gate['ragecost'] = 0;
		$gate['spcost'] = 0;

		// 25% chance of crisis gate
		if (rand(1, 100) <= 25) {
			$gate['hp_crisis'] = rand(25, 40); // Activates only when HP <= ratio%
		}
	}

	// 3. Draw 2-3 Atomic Effects from $c37_pool_components
	$effect_count = ($lvl >= 14 || rand(1, 100) <= 25) ? 3 : 2;

	$hook_compatible_keys = array();
	$general_keys = array();

	foreach ($c37_pool_components as $ckey => $cdata) {
		if (!empty($cdata['hooks']) && in_array($hook_id, $cdata['hooks'])) {
			$hook_compatible_keys[] = $ckey;
		} else {
			$general_keys[] = $ckey;
		}
	}

	$drawn_effect_keys = array();
	$chosen_categories = array();

	// First draw from hook-compatible components
	shuffle($hook_compatible_keys);
	foreach ($hook_compatible_keys as $ckey) {
		if (count($drawn_effect_keys) >= $effect_count) break;
		$cat = $c37_pool_components[$ckey]['category'];
		if (!in_array($cat, $chosen_categories)) {
			$drawn_effect_keys[] = $ckey;
			$chosen_categories[] = $cat;
		}
	}

	// If more effects needed, draw from general components
	if (count($drawn_effect_keys) < $effect_count) {
		shuffle($general_keys);
		foreach ($general_keys as $ckey) {
			if (count($drawn_effect_keys) >= $effect_count) break;
			$cat = $c37_pool_components[$ckey]['category'];
			if (!in_array($cat, $chosen_categories)) {
				$drawn_effect_keys[] = $ckey;
				$chosen_categories[] = $cat;
			}
		}
	}

	// Roll dynamic parameters for each drawn effect
	$compiled_effects = array();
	$roots_drawn = array();

	foreach ($drawn_effect_keys as $ekey) {
		$edef = $c37_pool_components[$ekey];
		$max = $edef['max'];
		$unit = isset($edef['unit']) ? $edef['unit'] : '';
		$archetype = isset($edef['archetype']) ? $edef['archetype'] : 'PASSIVE_CONTINUOUS';

		// Dynamic lower bound calculation based on skill nature:
		// Permanent / Passive skills (HOOK_PANEL): lower bound is -25% of upper bound to protect base attributes
		// One-shot / Triggered skills (Combat & exploration hooks): lower bound is -50% of upper bound (e.g. max 20 -> min -10)
		// Simulating bad luck, corrupted random variation, and backfire in classic TMTRAINER style!
		$is_scalable_stat = ($max > 5 && $unit !== '次' && $unit !== '个');
		if ($is_scalable_stat) {
			$is_permanent_passive = ($hook_id === 'HOOK_PANEL');
			$ratio = $is_permanent_passive ? -0.25 : -0.50;
			$min = (int)round($ratio * $max);
		} else {
			$min = $edef['min'];
		}

		$eff_entry = array(
			'key' => $ekey,
			'category' => $edef['category'],
			'archetype' => $archetype,
			'min' => $min,
			'max' => $max,
			'val' => rand($min, $max),
			'unit' => $unit,
			'name' => $edef['name'],
			'tier' => isset($edef['tier']) ? $edef['tier'] : 'standard',
			'max_charges' => isset($edef['max_charges']) ? $edef['max_charges'] : 0,
			'proc_rate' => isset($edef['proc_rate']) ? $edef['proc_rate'] : 100,
		);

		// Special metadata for elements
		if (!empty($edef['elements'])) {
			$elem_keys = array_keys($edef['elements']);
			$chosen_elem = $elem_keys[array_rand($elem_keys)];
			$eff_entry['element'] = $chosen_elem;
			$eff_entry['elem_name'] = $edef['elements'][$chosen_elem];
		} elseif ($ekey == 'EFF_EX_DMG' || $edef['category'] == 'EX_DMG') {
			$elem_map = array('u' => '灼焰', 'i' => '冻气', 'e' => '电气', 'p' => '毒性', 'w' => '音波', 'd' => '爆炸');
			$elem_keys = array_keys($elem_map);
			$chosen_elem = $elem_keys[array_rand($elem_keys)];
			$eff_entry['element'] = $chosen_elem;
			$eff_entry['elem_name'] = $elem_map[$chosen_elem];
		}

		// Special metadata for statuses
		if (!empty($edef['statuses'])) {
			$st_keys = array_keys($edef['statuses']);
			$chosen_st = $st_keys[array_rand($st_keys)];
			$eff_entry['status'] = $chosen_st;
			$eff_entry['status_name'] = $edef['statuses'][$chosen_st];
		} elseif ($ekey == 'EFF_INFLICT_STATUS' || $edef['category'] == 'INFLICT_STATUS') {
			$st_map = array('p' => '猛毒', 'u' => '灼伤', 'i' => '冻伤', 'e' => '麻痹', 'w' => '混乱');
			$st_keys = array_keys($st_map);
			$chosen_st = $st_keys[array_rand($st_keys)];
			$eff_entry['status'] = $chosen_st;
			$eff_entry['status_name'] = $st_map[$chosen_st];
		}

		$compiled_effects[] = $eff_entry;
		if (!empty($edef['roots'])) {
			$roots_drawn[] = $edef['roots'][array_rand($edef['roots'])];
		}
	}

	// 20% Chance of Backfire Wildcard on powerful rolls or Lv 7+
	$has_backfire = false;
	if ($lvl >= 7 && rand(1, 100) <= 22) {
		$bf_keys = array_keys($c37_backfire_pool);
		$bf_key = $bf_keys[array_rand($bf_keys)];
		$bf_def = $c37_backfire_pool[$bf_key];
		$compiled_effects[] = array(
			'key' => $bf_key,
			'name' => $bf_def['name'],
			'category' => 'BACKFIRE',
			'archetype' => 'INSTANT_ACTIVE',
			'min' => $bf_def['min'],
			'max' => $bf_def['max'],
			'val' => rand($bf_def['min'], $bf_def['max']),
			'unit' => $bf_def['unit']
		);
		$has_backfire = true;
	}

	// 4. Procedural Name Generation (Glitchified Short Tag based on Source Identity)
	$skill_name = c37_generate_skill_name($compiled_effects, $hook_id, $has_backfire);

	// 5. Build Dynamic Descriptions
	$desc_data = c37_build_skill_desc($hook_info, $gate, $compiled_effects);

	// 6. Assemble Full $cskills Structure
	$sk_def = array(
		'name' => $skill_name,
		'tags' => $hook_info['tags'],
		'desc' => $desc_data['desc'],
		'bdesc' => $desc_data['bdesc'],
		'vars' => array(
			'rate' => $gate['proc_rate'],
			'ragecost' => !empty($gate['ragecost']) ? $gate['ragecost'] : 0,
			'spcost' => !empty($gate['spcost']) ? $gate['spcost'] : 0,
		),
		'c37_meta' => array(
			'hook' => $hook_id,
			'gate' => $gate,
			'effects' => $compiled_effects,
			'lvl_minted' => $lvl
		)
	);

	if (!empty($gate['wepk'])) {
		$sk_def['wepk'] = $gate['wepk'];
	}

	if ($hook_id == 'HOOK_ATK_CMD') {
		$sk_def['bdesc'] = $desc_data['bdesc'];
	} elseif ($hook_id == 'HOOK_PANEL') {
		$sk_def['tags'] = array('active');
		$sk_def['events'] = array('c37_panel');
		$sk_def['cost'] = 1;
		$sk_def['input'] = '编译';
	}

	// Construct unlock requirements for engine compatibility
	$unlock_rules = array();
	$lock_descs = array();

	if (!empty($gate['wepk'])) {
		$wep_check = array();
		$wep_names = array();
		foreach ($gate['wepk'] as $wk) {
			if (isset($c37_wepk_names[$wk])) {
				$wep_check[] = "[:wep_kind:] == \"{$wk}\"";
				$wep_names[] = $c37_wepk_names[$wk];
			}
		}
		if (!empty($wep_check)) {
			$unlock_rules['wep_kind'] = implode(' || ', $wep_check);
			$lock_descs['wep_kind'] = '需持有' . implode('/', $wep_names) . '武器';
		}
	}

	if (!empty($gate['hp_crisis'])) {
		$unlock_rules['hp+mhp'] = "[:hp:] <= [:mhp:] * " . ($gate['hp_crisis'] / 100);
		$lock_descs['hp+mhp'] = "生命值需低于{$gate['hp_crisis']}%";
	}

	if (!empty($unlock_rules)) {
		$sk_def['unlock'] = $unlock_rules;
		$sk_def['lockdesc'] = count($lock_descs) == 1 ? reset($lock_descs) : $lock_descs;
	}

	return $sk_def;
}

/**
 * Glitchifies plain Chinese words / terms via UTF-8 to GBK mis-interpretation,
 * producing authentic encoding error strings so players cannot recognize original source words.
 */
function c37_glitch_text($str)
{
	if (empty($str)) return '';
	// Convert UTF-8 bytes to GBK interpretation
	$gbk = @mb_convert_encoding($str, 'UTF-8', 'GBK');
	$gbk = str_replace(array('?', "\0"), '', $gbk);
	if (!empty(trim($gbk))) {
		return trim($gbk);
	}
	// Fallback to Latin-1
	$fallback = @mb_convert_encoding($str, 'UTF-8', 'ISO-8859-1');
	return trim($fallback);
}

/**
 * Encodes arabic digits 0-9 into the 10 Greek letters of the Type 92 Flame Cipher:
 * 0 -> θ (Theta / Zero)
 * 1 -> α (Alpha)
 * 2 -> η (Eta)
 * 3 -> λ (Lambda)
 * 4 -> ρ (Rho)
 * 5 -> ψ (Psi)
 * 6 -> ω (Omega)
 * 7 -> μ (Mu)
 * 8 -> ξ (Xi)
 * 9 -> δ (Delta)
 */
function c37_num_to_flame($val)
{
	$map = array(
		'0' => 'θ',
		'1' => 'α',
		'2' => 'η',
		'3' => 'λ',
		'4' => 'ρ',
		'5' => 'ψ',
		'6' => 'ω',
		'7' => 'μ',
		'8' => 'ξ',
		'9' => 'δ'
	);
	return strtr((string)$val, $map);
}

/**
 * Procedural name generator: concise UNBRACKETED tags deriving from source club / skill identity,
 * combined with authentic mojibake, Flame cipher letters, and hex/error tokens.
 * Completely avoids enclosing brackets ([], «», 【】, 〔〕, §§) so no format markers stand out.
 */
function c37_generate_skill_name($effects_drawn, $hook_id, $has_backfire = false)
{
	global $c37_glitch_dict;

	$primary_eff = !empty($effects_drawn[0]) ? $effects_drawn[0] : array('key' => 'c37_glitch');
	$ekey = $primary_eff['key'];

	// 1. Identify source category / club ID
	$source_key = 's_hp';
	$source_cid = 0;

	if (preg_match('/^c(\d+)_/i', $ekey, $m)) {
		$source_cid = (int)$m[1];
		$source_key = $source_cid;
	} elseif (strpos($ekey, 's_hp') === 0) {
		$source_key = 's_hp';
	} elseif (strpos($ekey, 's_ad') === 0) {
		$source_key = 's_ad';
	} elseif (strpos($ekey, 'f_heal') === 0) {
		$source_key = 'f_heal';
	} elseif (strpos($ekey, 'EFF_BACKFIRE') === 0) {
		$source_key = 'backfire';
	} elseif (strpos($ekey, 'npc_') === 0) {
		$source_key = 'npc';
	}

	// 2. Extract Glitchified Root using authentic UTF-8 bytes decoded as GBK or Shift-JIS
	$club_roots = !empty($c37_glitch_dict['club_roots']) ? $c37_glitch_dict['club_roots'] : array();
	$glitched_root = '閿';

	if (isset($club_roots[$source_key])) {
		$c_data = $club_roots[$source_key];
		$use_sjis = (rand(1, 100) <= 35 && !empty($c_data['sjis']));
		$cand = $use_sjis ? $c_data['sjis'] : $c_data['gbk'];
		$glitched_root = $cand[array_rand($cand)];
	} elseif (!empty($primary_eff['name'])) {
		$glitched_root = c37_glitch_text($primary_eff['name']);
		if (mb_strlen($glitched_root, 'UTF-8') > 2) {
			$glitched_root = mb_substr($glitched_root, 0, 2, 'UTF-8');
		}
	}

	$flame_letters = !empty($c37_glitch_dict['flame_upper']) ? array_values($c37_glitch_dict['flame_upper']) : array('Ψ', 'Ω', 'Λ', 'Ρ', 'Μ', 'Д');
	$hex_tokens = !empty($c37_glitch_dict['hex_tokens']) ? array('0xCC', '0xCD', '0xFF', 'NaN', '0x00', '0xFE', '0x26', '0xDEAD') : array('0xFF', 'NaN');

	$flame_char = $flame_letters[array_rand($flame_letters)];
	$hex = $hex_tokens[array_rand($hex_tokens)];

	$style = rand(1, 5);
	// Pure unbracketed corrupted strings
	if ($source_cid > 0 && rand(1, 100) <= 45) {
		$connectors = array('·', '_', '::', '.');
		$conn = $connectors[array_rand($connectors)];
		return "Λ{$source_cid}{$conn}{$glitched_root}";
	} elseif ($style == 1) {
		return "{$glitched_root}::{$hex}";
	} elseif ($style == 2) {
		return "{$glitched_root}_{$hex}";
	} elseif ($style == 3) {
		return "{$glitched_root}·{$flame_char}";
	} elseif ($style == 4) {
		return "{$flame_char}_{$glitched_root}";
	} else {
		return "{$glitched_root}.{$hex}";
	}
}

/**
 * Returns a random glitch delimiter to insert between description tokens without enclosing them.
 */
function c37_random_glitch_sep()
{
	global $c37_glitch_dict;
	$blocks = array('░', '▒', '▓', '█');
	$signs = array('»', '«', '::', '//', '§', '‡', '※', '|', '~');
	$mojibake = !empty($c37_glitch_dict['cn_chars']) ? $c37_glitch_dict['cn_chars'] : array('閿', '縺', '鍧');
	$flame = !empty($c37_glitch_dict['flame_upper']) ? array_values($c37_glitch_dict['flame_upper']) : array('Ψ', 'Ω');
	$hex = array('0xCD', '0xCC', 'NaN', '0xFF', '0xFE');

	$type = rand(1, 5);
	if ($type == 1) {
		return ' ' . $blocks[array_rand($blocks)] . ' ';
	} elseif ($type == 2) {
		return ' ' . $signs[array_rand($signs)] . ' ';
	} elseif ($type == 3) {
		return ' ' . $blocks[array_rand($blocks)] . $mojibake[array_rand($mojibake)] . $blocks[array_rand($blocks)] . ' ';
	} elseif ($type == 4) {
		return ' ' . $signs[array_rand($signs)] . $flame[array_rand($flame)] . $signs[array_rand($signs)] . ' ';
	} else {
		return ' //' . $hex[array_rand($hex)] . ' ';
	}
}

/**
 * Builds unbracketed, fully glitchified descriptions where:
 * - All Chinese words pass through UTF-8->GBK error conversion so players cannot recognize original names.
 * - All numbers are encoded in Type 92 Flame Cipher (10 Greek letters for digits 0-9).
 */
function c37_build_skill_desc($hook_info, $gate, $effects)
{
	global $c37_wepk_names;
	$tokens = array();

	// Hook token (glitchified, unbracketed)
	$hook_terms = array(
		'HOOK_ATK_HIT' => '普攻',
		'HOOK_ATK_CMD' => '指令',
		'HOOK_DMG_RECV' => '受击',
		'HOOK_KILL' => '致命',
		'HOOK_EXPLORE' => '探索',
		'HOOK_PANEL' => '面板'
	);
	$hid = isset($hook_info['id']) ? $hook_info['id'] : '';
	$htext = isset($hook_terms[$hid]) ? $hook_terms[$hid] : $hid;
	$tokens[] = c37_glitch_text($htext);

	// Gate tokens (glitchified text, flame cipher numbers, unbracketed)
	if (!empty($gate['proc_rate']) && $hid !== 'HOOK_ATK_CMD' && $hid !== 'HOOK_PANEL') {
		$tokens[] = c37_glitch_text('率') . ":" . c37_num_to_flame($gate['proc_rate']) . "%";
	}
	if (!empty($gate['wepk'])) {
		$wnames = array();
		foreach ($gate['wepk'] as $wk) {
			$worig = isset($c37_wepk_names[$wk]) ? $c37_wepk_names[$wk] : $wk;
			$wnames[] = c37_glitch_text($worig);
		}
		$tokens[] = c37_glitch_text('限') . ":" . implode('/', $wnames);
	}
	if (!empty($gate['ragecost'])) {
		$tokens[] = c37_glitch_text('怒') . ":" . c37_num_to_flame($gate['ragecost']);
	}
	if (!empty($gate['spcost'])) {
		$tokens[] = c37_glitch_text('体') . ":" . c37_num_to_flame($gate['spcost']);
	}
	if (!empty($gate['hp_crisis'])) {
		$tokens[] = c37_glitch_text('危') . ":≤" . c37_num_to_flame($gate['hp_crisis']) . "%";
	}

	// Effect tokens (glitchified text, flame cipher numbers, dynamic ranges, unbracketed)
	foreach ($effects as $eff) {
		$raw_name = !empty($eff['name']) ? $eff['name'] : '词条';
		$g_name = c37_glitch_text($raw_name);

		$min = isset($eff['min']) ? $eff['min'] : (isset($eff['val']) ? $eff['val'] : 0);
		$max = isset($eff['max']) ? $eff['max'] : (isset($eff['val']) ? $eff['val'] : 0);
		$raw_unit = isset($eff['unit']) ? $eff['unit'] : '';
		$g_unit = ($raw_unit === '%' || $raw_unit === '') ? $raw_unit : c37_glitch_text($raw_unit);

		if ($min != $max) {
			$f_min = c37_num_to_flame(abs($min));
			$f_max = c37_num_to_flame(abs($max));
			$min_str = ($min > 0) ? "+{$f_min}" : ($min < 0 ? "-{$f_min}" : "θ");
			$max_str = ($max > 0) ? "+{$f_max}" : ($max < 0 ? "-{$f_max}" : "θ");
			$tokens[] = "{$g_name}:{$min_str}{$g_unit}~{$max_str}{$g_unit}";
		} else {
			$f_val = c37_num_to_flame(abs($max));
			$val_str = ($max > 0) ? "+{$f_val}" : ($max < 0 ? "-{$f_val}" : "θ");
			$tokens[] = "{$g_name}:{$val_str}{$g_unit}";
		}

		if (!empty($eff['elem_name'])) {
			$tokens[] = c37_glitch_text('属性') . ":" . c37_glitch_text($eff['elem_name']);
		}
		if (!empty($eff['status_name'])) {
			$tokens[] = c37_glitch_text('异常') . ":" . c37_glitch_text($eff['status_name']);
		}
		if (!empty($eff['max_charges'])) {
			$tokens[] = c37_glitch_text('局限') . ":" . c37_num_to_flame($eff['max_charges']) . c37_glitch_text('次');
		}
		if (!empty($eff['proc_rate']) && $eff['proc_rate'] < 100) {
			$tokens[] = c37_glitch_text('概') . ":" . c37_num_to_flame($eff['proc_rate']) . "%";
		}
	}

	// Passive continuous archetype tag
	$has_passive = false;
	foreach ($effects as $eff) {
		if (isset($eff['archetype']) && $eff['archetype'] === 'PASSIVE_CONTINUOUS') {
			$has_passive = true;
			break;
		}
	}
	if ($has_passive) {
		$tokens[] = c37_glitch_text('不可叠加');
	}

	// Assemble full description with random glitch separators between tokens
	$full_desc = '';
	for ($i = 0; $i < count($tokens); $i++) {
		if ($i > 0) {
			$full_desc .= c37_random_glitch_sep();
		}
		$full_desc .= $tokens[$i];
	}

	return array(
		'desc' => $full_desc,
		'bdesc' => implode(' ', $tokens)
	);
}

/**
 * Dynamically rolls the runtime value of an effect every time it is triggered.
 * If effect definition has min and max bounds, generates a fresh random integer in [min, max].
 */
function c37_roll_eff_val($eff)
{
	if (isset($eff['min']) && isset($eff['max'])) {
		if ($eff['min'] > $eff['max']) {
			return rand($eff['max'], $eff['min']);
		}
		return rand($eff['min'], $eff['max']);
	}
	return isset($eff['val']) ? $eff['val'] : 0;
}

# -----------------------------------------------------------------------------
# Runtime Dynamic Injection & Persistence
# -----------------------------------------------------------------------------

/**
 * Dynamically injects all compiled Club 37 skills from $data['clbpara']['c37_skills']
 * into the global $cskills registry at runtime.
 * 
 * @param array $data Character/Player data array.
 */
function c37_inject_skills(&$data)
{
	global $cskills;
	if (empty($data['clbpara'])) return;

	if (!is_array($data['clbpara'])) {
		$data['clbpara'] = get_clbpara($data['clbpara']);
	}

	$c37_skills = isset($data['clbpara']['c37_skills']) && is_array($data['clbpara']['c37_skills']) 
		? $data['clbpara']['c37_skills'] 
		: array();

	// Inject compiled skills and empty slot placeholders up to 7 slots
	for ($s = 1; $s <= 7; $s++) {
		$slot_id = "c37_sk_{$s}";
		if (isset($c37_skills[$slot_id])) {
			$cskills[$slot_id] = $c37_skills[$slot_id];
		} else {
			$cskills[$slot_id] = array(
				'name' => '<span class="grey">░未编译░</span>',
				'tags' => array('passive'),
				'desc' => '<span class="grey">空置插槽。消耗 1 点技能点编译抽取全新错位技能。</span>',
				'bdesc' => '空置插槽。消耗 1 点技能点编译抽取全新错位技能。',
				'num_input' => 0,
				'is_empty_slot' => 1,
				'input' => '',
			);
		}

		// Ensure slots up to 7 are registered in the player skill list for Club 37
		if (!empty($data['club']) && $data['club'] == 37) {
			if (empty($data['clbpara']['skill'])) {
				$data['clbpara']['skill'] = array();
			}
			if (!in_array($slot_id, $data['clbpara']['skill'])) {
				$data['clbpara']['skill'][] = $slot_id;
			}
		}
	}
}

/**
 * Initializes a player entering Club 37, generating their baseline glitch skills (5 starter slots).
 */
function c37_init_player(&$data, $draw_count = 5)
{
	global $log;
	if (empty($data['clbpara'])) $data['clbpara'] = array();
	$data['clbpara'] = get_clbpara($data['clbpara']);

	if (empty($data['clbpara']['c37_skills'])) {
		$data['clbpara']['c37_skills'] = array();
		$lvl = !empty($data['lvl']) ? $data['lvl'] : 1;

		for ($s = 1; $s <= $draw_count; $s++) {
			$starter_skill = c37_stitch_skill($lvl);
			$slot_id = "c37_sk_{$s}";
			$data['clbpara']['c37_skills'][$slot_id] = $starter_skill;
		}

		$data['clbpara']['c37_last_lvl'] = $lvl;
		$data['clbpara']['c37_milestones_granted'] = $draw_count;

		c37_inject_skills($data);

		for ($s = 1; $s <= 7; $s++) {
			$slot_id = "c37_sk_{$s}";
			getclubskill($slot_id, $data['clbpara']);
		}
		$log .= "<span class=\"gold\">【GZITZHEZ】数据流注入完成！瞬间编译获得了{$draw_count}个错位技能！</span><br>";
	}
}

/**
 * Clears Club 37 skills if club is lost/changed.
 */
function c37_clear_skills(&$data)
{
	if (empty($data['clbpara'])) return;
	$data['clbpara'] = get_clbpara($data['clbpara']);

	for ($s = 1; $s <= 7; $s++) {
		$sk_id = "c37_sk_{$s}";
		lostclubskill($sk_id, $data['clbpara']);
	}
	unset($data['clbpara']['c37_skills']);
	unset($data['clbpara']['c37_last_lvl']);
	unset($data['clbpara']['c37_milestones_granted']);
}

/**
 * Evaluates level milestones for Club 37.
 * Automatic rewriting on level-up is disabled per design.
 * Players manually draw or redraw skills using skill points.
 */
function c37_check_levelup_milestone(&$pa)
{
	// Automatic rewrite on level-up disabled.
	return;
}

# -----------------------------------------------------------------------------
# Combat Hook Execution Pipeline
# -----------------------------------------------------------------------------

/**
 * Checks passive/battle command trigger validity for a Club 37 skill.
 */
function c37_check_skill_trigger($sk, &$pa, &$pd, $active, $hook_type)
{
	global $cskills;

	if (empty($cskills[$sk]) || empty($cskills[$sk]['c37_meta'])) return 0;

	$meta = $cskills[$sk]['c37_meta'];
	if ($meta['hook'] != $hook_type) return 0;

	$gate = $meta['gate'];

	// 1. Weapon Gate
	if (!empty($gate['wepk'])) {
		$wkind = isset($pa['wep_kind']) ? $pa['wep_kind'] : '';
		if (!in_array($wkind, $gate['wepk'])) return 0;
	}

	// 2. Crisis HP Gate
	if (!empty($gate['hp_crisis'])) {
		if ($pa['hp'] > $pa['mhp'] * ($gate['hp_crisis'] / 100)) return 0;
	}

	// 3. Proc Dice
	$rate = isset($cskills[$sk]['vars']['rate']) ? $cskills[$sk]['vars']['rate'] : 100;
	if ($rate < 100) {
		$dice = diceroll(99);
		if ($dice >= $rate) return 0;
	}

	return 1;
}

/**
 * Applies physical damage multiplier from active C37 skills.
 * Enforces unstackable rule for PASSIVE_CONTINUOUS: only highest rolled value per category takes effect!
 */
function c37_calc_damage_p(&$pa, &$pd, $active)
{
	global $log, $cskills;

	$bonus_p = 1.0;
	if (empty($pa['clbpara']['skill'])) return $bonus_p;

	$highest_passives = array();
	$instant_bonuses = array();

	foreach ($pa['clbpara']['skill'] as $sk) {
		if (strpos($sk, 'c37_sk_') === 0 && !empty($pa['c37_active_' . $sk])) {
			if (!empty($cskills[$sk]['c37_meta']['effects'])) {
				foreach ($cskills[$sk]['c37_meta']['effects'] as $eff) {
					$cat = isset($eff['category']) ? $eff['category'] : '';
					$archetype = isset($eff['archetype']) ? $eff['archetype'] : 'PASSIVE_CONTINUOUS';

					$is_phy_mult = ($eff['key'] == 'EFF_PHY_MULT' || $cat == 'PHY_DMG_MULT' || $cat == 'THROW_DMG_BOOST' || $cat == 'AVENGE_MULT' || $cat == 'MONEY_DMG_MULT' || $cat == 'SCALING_PHY_DMG');

					if ($is_phy_mult) {
						$cur_val = c37_roll_eff_val($eff);
						if ($cur_val != 0) {
							if ($archetype === 'PASSIVE_CONTINUOUS') {
								// Unstackable passive: only the highest value for this category takes effect!
								$dedup_key = !empty($cat) ? $cat : 'PHY_DMG_MULT';
								if (!isset($highest_passives[$dedup_key]) || $cur_val > $highest_passives[$dedup_key]['val']) {
									$highest_passives[$dedup_key] = array(
										'val' => $cur_val,
										'sk_name' => $cskills[$sk]['name']
									);
								}
							} else {
								// Active command or temporary buff
								$instant_bonuses[] = array(
									'val' => $cur_val,
									'sk_name' => $cskills[$sk]['name']
								);
							}
						}
					}
				}
			}
		}
	}

	// Apply deduplicated highest passive values
	foreach ($highest_passives as $pcat => $pdata) {
		$bonus_p *= (1 + $pdata['val'] / 100);
		if ($pdata['val'] >= 0) {
			$log .= "<span class=\"yellow\">「{$pdata['sk_name']}」被动生效，使物理伤害提升了{$pdata['val']}%！</span><br>";
		} else {
			$log .= "<span class=\"red\">「{$pdata['sk_name']}」被动错位反噬，使物理伤害削减了" . abs($pdata['val']) . "%！</span><br>";
		}
	}

	// Apply active/buff bonuses
	foreach ($instant_bonuses as $idata) {
		$bonus_p *= (1 + $idata['val'] / 100);
		if ($idata['val'] >= 0) {
			$log .= "<span class=\"yellow\">「{$idata['sk_name']}」使物理伤害提升了{$idata['val']}%！</span><br>";
		} else {
			$log .= "<span class=\"red\">「{$idata['sk_name']}」产生错位反噬，物理伤害削减了" . abs($idata['val']) . "%！</span><br>";
		}
	}

	return $bonus_p;
}

/**
 * Applies armor penetration and defense shred from active C37 skills.
 */
function c37_apply_pierce_events(&$pa, &$pd, $active)
{
	global $log, $cskills;

	if (empty($pa['clbpara']['skill'])) return;

	foreach ($pa['clbpara']['skill'] as $sk) {
		if (strpos($sk, 'c37_sk_') === 0 && !empty($pa['c37_active_' . $sk])) {
			if (!empty($cskills[$sk]['c37_meta']['effects'])) {
				foreach ($cskills[$sk]['c37_meta']['effects'] as $eff) {
					$cat = isset($eff['category']) ? $eff['category'] : '';
					if ($eff['key'] == 'EFF_ARMOR_PIERCE' || $cat == 'ARMOR_PIERCE') {
						$pa['pierce_flag'] = 1;
						$pd['phy_def_flag'] = 0;
						$log .= "<span class=\"yellow\">「{$cskills[$sk]['name']}」撕裂了{$pd['nm']}的防御力场！</span><br>";
					}
				}
			}
		}
	}
}

/**
 * Adds fixed unmitigated true damage from active C37 skills.
 */
function c37_calc_fixed_dmg(&$pa, &$pd, $active)
{
	global $log, $cskills;

	$extra_dmg = 0;
	if (empty($pa['clbpara']['skill'])) return $extra_dmg;

	foreach ($pa['clbpara']['skill'] as $sk) {
		if (strpos($sk, 'c37_sk_') === 0 && !empty($pa['c37_active_' . $sk])) {
			if (!empty($cskills[$sk]['c37_meta']['effects'])) {
				foreach ($cskills[$sk]['c37_meta']['effects'] as $eff) {
					$cat = isset($eff['category']) ? $eff['category'] : '';
					if ($eff['key'] == 'EFF_FIXED_DMG' || $cat == 'FIXED_DMG' || $cat == 'GAP_FIXED_DMG') {
						$cur_val = c37_roll_eff_val($eff);
						$extra_dmg += $cur_val;
						if ($cur_val >= 0) {
							$log .= "<span class=\"yellow\">「{$cskills[$sk]['name']}」附加了{$cur_val}点真实定值伤害！</span><br>";
						} else {
							$log .= "<span class=\"red\">「{$cskills[$sk]['name']}」定值能量反冲，扣减了" . abs($cur_val) . "点真实伤害！</span><br>";
						}
					}
				}
			}
		}
	}
	return $extra_dmg;
}

/**
 * Injects elemental attributes from active C37 skills.
 */
function c37_apply_ex_att(&$pa, &$pd, $active, &$ex_keys)
{
	global $log, $cskills;

	if (empty($pa['clbpara']['skill'])) return;

	foreach ($pa['clbpara']['skill'] as $sk) {
		if (strpos($sk, 'c37_sk_') === 0 && !empty($pa['c37_active_' . $sk])) {
			if (!empty($cskills[$sk]['c37_meta']['effects'])) {
				foreach ($cskills[$sk]['c37_meta']['effects'] as $eff) {
					$cat = isset($eff['category']) ? $eff['category'] : '';
					if (($eff['key'] == 'EFF_EX_DMG' || $cat == 'EX_DMG') && !empty($eff['element'])) {
						if (!in_array($eff['element'], $ex_keys)) {
							$ex_keys[] = $eff['element'];
							$log .= "<span class=\"yellow\">「{$cskills[$sk]['name']}」附加了{$eff['elem_name']}属性攻击！</span><br>";
						}
					}
				}
			}
		}
	}
}

/**
 * Adds extra strike counts from active C37 skills.
 */
function c37_apply_extra_hits(&$pa, &$pd, $active, &$atk_t)
{
	global $log, $cskills;

	if (empty($pa['clbpara']['skill'])) return;

	foreach ($pa['clbpara']['skill'] as $sk) {
		if (strpos($sk, 'c37_sk_') === 0 && !empty($pa['c37_active_' . $sk])) {
			if (!empty($cskills[$sk]['c37_meta']['effects'])) {
				foreach ($cskills[$sk]['c37_meta']['effects'] as $eff) {
					$cat = isset($eff['category']) ? $eff['category'] : '';
					if ($eff['key'] == 'EFF_MULTI_HIT' || $cat == 'MULTI_HIT') {
						$cur_val = max(1, c37_roll_eff_val($eff));
						$atk_t += $cur_val;
						$log .= "<span class=\"yellow\">「{$cskills[$sk]['name']}」追加了{$cur_val}次攻击打击！</span><br>";
					}
				}
			}
		}
	}
}

/**
 * Calculates incoming damage reduction from defensive C37 skills.
 * Enforces unstackable rule for PASSIVE_CONTINUOUS: only highest reduction per category applies!
 */
function c37_calc_damage_def_p(&$pa, &$pd, $active)
{
	global $log, $cskills;

	$reduc_factor = 1.0;
	if (empty($pd['clbpara']['skill'])) return $reduc_factor;

	$highest_passives = array();
	$instant_reductions = array();

	foreach ($pd['clbpara']['skill'] as $sk) {
		if (strpos($sk, 'c37_sk_') === 0 && !empty($pd['c37_active_' . $sk])) {
			if (!empty($cskills[$sk]['c37_meta']['effects'])) {
				foreach ($cskills[$sk]['c37_meta']['effects'] as $eff) {
					$cat = isset($eff['category']) ? $eff['category'] : '';
					$archetype = isset($eff['archetype']) ? $eff['archetype'] : 'PASSIVE_CONTINUOUS';

					$is_def_reduce = ($eff['key'] == 'EFF_DMG_REDUCE' || $cat == 'DMG_REDUCE' || $cat == 'WEP_DEF_CONVERT' || $cat == 'CRISIS_DEF_BOOST');

					if ($is_def_reduce) {
						$cur_val = c37_roll_eff_val($eff);
						if ($cur_val != 0) {
							if ($archetype === 'PASSIVE_CONTINUOUS') {
								$dedup_key = !empty($cat) ? $cat : 'DMG_REDUCE';
								if (!isset($highest_passives[$dedup_key]) || $cur_val > $highest_passives[$dedup_key]['val']) {
									$highest_passives[$dedup_key] = array(
										'val' => $cur_val,
										'sk_name' => $cskills[$sk]['name']
									);
								}
							} else {
								$instant_reductions[] = array(
									'val' => $cur_val,
									'sk_name' => $cskills[$sk]['name']
								);
							}
						}
					}
				}
			}
		}
	}

	foreach ($highest_passives as $dcat => $ddata) {
		$reduc_factor *= (1 - $ddata['val'] / 100);
		if ($ddata['val'] >= 0) {
			$log .= "<span class=\"yellow\">「{$ddata['sk_name']}」被动护体，削减了{$ddata['val']}%的受创伤害！</span><br>";
		} else {
			$log .= "<span class=\"red\">「{$ddata['sk_name']}」护盾破裂反噬，受到伤害加深了" . abs($ddata['val']) . "%！</span><br>";
		}
	}

	foreach ($instant_reductions as $idata) {
		$reduc_factor *= (1 - $idata['val'] / 100);
		if ($idata['val'] >= 0) {
			$log .= "<span class=\"yellow\">「{$idata['sk_name']}」削减了{$idata['val']}%的受创伤害！</span><br>";
		} else {
			$log .= "<span class=\"red\">「{$idata['sk_name']}」受到伤害加深了" . abs($idata['val']) . "%！</span><br>";
		}
	}

	return $reduc_factor;
}

/**
 * Post-combat triggers (Lifesteal, SP Burn, Status Infliction, Loot Steal, Banish, Recoil).
 */
function c37_apply_attack_finish(&$pa, &$pd, $active)
{
	global $log, $cskills, $plsinfo, $mapinfo;

	if (empty($pa['clbpara']['skill'])) return;

	$highest_lifesteal = 0;
	$highest_lifesteal_name = '';

	$highest_sp_burn = 0;
	$highest_sp_burn_name = '';

	foreach ($pa['clbpara']['skill'] as $sk) {
		if (strpos($sk, 'c37_sk_') === 0 && !empty($pa['c37_active_' . $sk])) {
			if (!empty($cskills[$sk]['c37_meta']['effects'])) {
				foreach ($cskills[$sk]['c37_meta']['effects'] as $eff) {
					$cat = isset($eff['category']) ? $eff['category'] : '';
					$archetype = isset($eff['archetype']) ? $eff['archetype'] : 'PASSIVE_CONTINUOUS';

					// 1. Lifesteal (Non-stackable for passive continuous)
					if (($eff['key'] == 'EFF_LIFESTEAL' || $cat == 'LIFESTEAL') && !empty($pa['final_damage']) && $pa['final_damage'] > 0) {
						$cur_val = c37_roll_eff_val($eff);
						if ($archetype === 'PASSIVE_CONTINUOUS') {
							if ($cur_val > $highest_lifesteal) {
								$highest_lifesteal = $cur_val;
								$highest_lifesteal_name = $cskills[$sk]['name'];
							}
						} else {
							if ($cur_val >= 0) {
								$heal = (int)round($pa['final_damage'] * ($cur_val / 100));
								$pa['hp'] = min($pa['mhp'], $pa['hp'] + $heal);
								$log .= "<span class=\"lime\">「{$cskills[$sk]['name']}」吸取了{$heal}点生命！</span><br>";
							} else {
								$self_dmg = (int)round($pa['final_damage'] * (abs($cur_val) / 100));
								$pa['hp'] = max(1, $pa['hp'] - $self_dmg);
								$log .= "<span class=\"red\">「{$cskills[$sk]['name']}」吸血过载反噬，自身受到{$self_dmg}点生命损伤！</span><br>";
							}
						}
					}

					// 2. SP Burn (Non-stackable for passive continuous)
					if (($eff['key'] == 'EFF_SP_BURN' || $cat == 'SP_BURN') && !empty($pa['final_damage']) && $pa['final_damage'] > 0) {
						$cur_val = c37_roll_eff_val($eff);
						if ($archetype === 'PASSIVE_CONTINUOUS') {
							if ($cur_val > $highest_sp_burn) {
								$highest_sp_burn = $cur_val;
								$highest_sp_burn_name = $cskills[$sk]['name'];
							}
						} else {
							if ($cur_val >= 0) {
								$sp_burn = (int)round($pa['final_damage'] * ($cur_val / 100));
								$pd['sp'] = max(0, $pd['sp'] - $sp_burn);
								$log .= "<span class=\"yellow\">「{$cskills[$sk]['name']}」燃烧了{$pd['nm']} {$sp_burn}点体力！</span><br>";
							} else {
								$self_sp = (int)round($pa['final_damage'] * (abs($cur_val) / 100));
								$pa['sp'] = max(0, $pa['sp'] - $self_sp);
								$log .= "<span class=\"red\">「{$cskills[$sk]['name']}」体能反流，自身耗损了{$self_sp}点体力！</span><br>";
							}
						}
					}

					// 3. Status Infliction
					if (($eff['key'] == 'EFF_INFLICT_STATUS' || $cat == 'INFLICT_STATUS' || $cat == 'INFLICT_POISON' || $cat == 'INFLICT_BURN' || $cat == 'INFLICT_PARALYZE') && !empty($eff['status'])) {
						$dice = diceroll(99);
						$cur_val = c37_roll_eff_val($eff);
						if ($dice < $cur_val) {
							get_inf_rev($pd, $eff['status']);
							$st_name = !empty($eff['status_name']) ? $eff['status_name'] : '异常';
							$log .= "<span class=\"red\">「{$cskills[$sk]['name']}」使{$pd['nm']}陷入了{$st_name}状态！</span><br>";
						}
					}

					// 4. Loot Steal
					if (($eff['key'] == 'EFF_LOOT_STEAL' || $cat == 'LOOT_STEAL') && !empty($pd['money']) && $pd['money'] > 0) {
						$cur_val = c37_roll_eff_val($eff);
						if ($cur_val >= 0) {
							$steal = (int)round($pd['money'] * ($cur_val / 100));
							$pd['money'] -= $steal;
							$pa['money'] += $steal;
							$log .= "<span class=\"yellow\">「{$cskills[$sk]['name']}」搜刮了{$pd['nm']} {$steal}元现金！</span><br>";
						} else {
							$loss = (int)round($pa['money'] * (abs($cur_val) / 100));
							$pa['money'] -= $loss;
							$pd['money'] += $loss;
							$log .= "<span class=\"red\">「{$cskills[$sk]['name']}」数据错乱，向{$pd['nm']}散落了{$loss}元现金！</span><br>";
						}
					}

					// 5. Map Banish
					if (($eff['key'] == 'EFF_MAP_BANISH' || $cat == 'MAP_BANISH') && $pd['hp'] > 0) {
						global $plsnum, $arealist, $areanum;
						$valid_pls = array();
						for ($p = 0; $p < $plsnum; $p++) {
							if ($p != $pd['pls']) $valid_pls[] = $p;
						}
						if (!empty($valid_pls)) {
							$target_pls = $valid_pls[array_rand($valid_pls)];
							$pd['pls'] = $target_pls;
							$collision_dmg = min($eff['val'], $pd['hp'] - 1);
							if ($collision_dmg > 0) $pd['hp'] -= $collision_dmg;
							$pls_name = isset($mapinfo['plsinfo'][$target_pls]) ? $mapinfo['plsinfo'][$target_pls] : '未知区域';
							$log .= "<span class=\"yellow\">「{$cskills[$sk]['name']}」将{$pd['nm']}放逐到了{$pls_name}，并造成{$collision_dmg}点冲击！</span><br>";
						}
					}

					// 6. Backfire Recoil
					if ($eff['key'] == 'EFF_BACKFIRE_RECOIL' && !empty($pa['final_damage']) && $pa['final_damage'] > 0) {
						$recoil = (int)round($pa['final_damage'] * ($eff['val'] / 100));
						$recoil = min($recoil, $pa['hp'] - 1);
						if ($recoil > 0) {
							$pa['hp'] -= $recoil;
							$log .= "<span class=\"red\">「{$cskills[$sk]['name']}」能量溢出反噬！对自身造成了{$recoil}点损伤！</span><br>";
						}
					}

					// 7. Backfire SP
					if ($eff['key'] == 'EFF_BACKFIRE_SP') {
						$pa['sp'] = max(0, $pa['sp'] - $eff['val']);
						$log .= "<span class=\"red\">「{$cskills[$sk]['name']}」过载耗损了自身{$eff['val']}点体力！</span><br>";
					}

					// 8. Backfire Noise
					if ($eff['key'] == 'EFF_BACKFIRE_NOISE') {
						$log .= "<span class=\"red\">「{$cskills[$sk]['name']}」爆发出刺耳啸叫，你的位置暴露了！</span><br>";
					}
				}
			}
		}
	}

	// Apply deduplicated highest passive lifesteal
	if ($highest_lifesteal != 0 && !empty($pa['final_damage']) && $pa['final_damage'] > 0) {
		if ($highest_lifesteal > 0) {
			$heal = (int)round($pa['final_damage'] * ($highest_lifesteal / 100));
			$pa['hp'] = min($pa['mhp'], $pa['hp'] + $heal);
			$log .= "<span class=\"lime\">「{$highest_lifesteal_name}」被动吸取了{$heal}点生命！</span><br>";
		} else {
			$self_dmg = (int)round($pa['final_damage'] * (abs($highest_lifesteal) / 100));
			$pa['hp'] = max(1, $pa['hp'] - $self_dmg);
			$log .= "<span class=\"red\">「{$highest_lifesteal_name}」被动吸血过载反噬，自身受到{$self_dmg}点生命损伤！</span><br>";
		}
	}

	// Apply deduplicated highest passive sp burn
	if ($highest_sp_burn != 0 && !empty($pa['final_damage']) && $pa['final_damage'] > 0) {
		if ($highest_sp_burn > 0) {
			$sp_burn = (int)round($pa['final_damage'] * ($highest_sp_burn / 100));
			$pd['sp'] = max(0, $pd['sp'] - $sp_burn);
			$log .= "<span class=\"yellow\">「{$highest_sp_burn_name}」被动燃烧了{$pd['nm']} {$sp_burn}点体力！</span><br>";
		} else {
			$self_sp = (int)round($pa['final_damage'] * (abs($highest_sp_burn) / 100));
			$pa['sp'] = max(0, $pa['sp'] - $self_sp);
			$log .= "<span class=\"red\">「{$highest_sp_burn_name}」体能反流，自身耗损了{$self_sp}点体力！</span><br>";
		}
	}
}

/**
 * Checks and triggers Death Ward (Survive fatal blow) on defender.
 */
function c37_check_revival(&$pa, &$pd, $active)
{
	global $log, $cskills, $now;

	if (empty($pd['clbpara']['skill'])) return 0;

	foreach ($pd['clbpara']['skill'] as $sk) {
		if (strpos($sk, 'c37_sk_') === 0) {
			if (!empty($cskills[$sk]['c37_meta']['effects'])) {
				foreach ($cskills[$sk]['c37_meta']['effects'] as $eff) {
					$cat = isset($eff['category']) ? $eff['category'] : '';
					if ($eff['key'] == 'EFF_DEATH_WARD' || $cat == 'DEATH_WARD') {
						$max_charges = !empty($eff['max_charges']) ? $eff['max_charges'] : 1;
						$charges_used = (int)get_skillpara($sk, 'ward_used', $pd['clbpara']);

						if ($charges_used < $max_charges) {
							set_skillpara($sk, 'ward_used', $charges_used + 1, $pd['clbpara']);
							$roll_pct = max(5, c37_roll_eff_val($eff));
							$revive_hp = (int)round($pd['mhp'] * ($roll_pct / 100));
							$pd['hp'] = max(1, $revive_hp);
							$pd['state'] = 0;
							$remaining = $max_charges - ($charges_used + 1);
							$log .= "<span class=\"lime\">【GZITZHEZ】时空指针回滚！「{$cskills[$sk]['name']}」重构了{$pd['nm']}的核心数据，使其保留了{$pd['hp']}点生命！（剩余充能：{$remaining}次）</span><br>";
							if(!empty($GLOBALS['db'])) addnews($now, 'c37_deathward', $pd['name'], $cskills[$sk]['name']);
							return 37;
						}
					}
				}
			}
		}
	}
	return 0;
}

/**
 * Executes HOOK_KILL effects when attacker kills defender.
 */
function c37_apply_kill_events(&$pa, &$pd, $active)
{
	global $log, $cskills, $now;

	if (empty($pa['clbpara']['skill'])) return;

	foreach ($pa['clbpara']['skill'] as $sk) {
		if (strpos($sk, 'c37_sk_') === 0 && isset($cskills[$sk]['c37_meta'])) {
			$meta = $cskills[$sk]['c37_meta'];
			if ($meta['hook'] === 'HOOK_KILL') {
				if (!c37_check_skill_trigger($sk, $pa, $pd, $active, 'HOOK_KILL')) {
					continue;
				}

				foreach ($meta['effects'] as $eff) {
					$cat = isset($eff['category']) ? $eff['category'] : '';
					$val = c37_roll_eff_val($eff);

					// 1. Gold loot / plunder
					if ($eff['key'] == 'c4_loot_gold' || $cat == 'GOLD_ON_KILL') {
						if ($val > 0) {
							$pa['money'] += $val;
							$log .= "<span class=\"yellow\">「{$cskills[$sk]['name']}」在击杀中掠夺了{$val}元！</span><br>";
						} elseif ($val < 0) {
							$lost = min($pa['money'], abs($val));
							$pa['money'] -= $lost;
							$log .= "<span class=\"red\">「{$cskills[$sk]['name']}」掠夺数据反向溢出，自掏腰包损失了{$lost}元！</span><br>";
						}
					}

					// 2. Resource plunder (% of target money)
					if ($eff['key'] == 'EFF_LOOT_STEAL' || $cat == 'LOOT_STEAL') {
						if ($val > 0) {
							$stolen = (int)round($pd['money'] * ($val / 100));
							if ($stolen > 0) {
								$pd['money'] -= $stolen;
								$pa['money'] += $stolen;
								$log .= "<span class=\"yellow\">「{$cskills[$sk]['name']}」掠夺了死者{$stolen}元！</span><br>";
							}
						} elseif ($val < 0) {
							$payout = (int)round($pa['money'] * (abs($val) / 100));
							if ($payout > 0) {
								$pa['money'] -= $payout;
								$pd['money'] += $payout;
								$log .= "<span class=\"red\">「{$cskills[$sk]['name']}」掠夺反噬，自掏腰包将{$payout}元散落在了尸体旁！</span><br>";
							}
						}
					}

					// 3. SP burn / restore on kill
					if ($eff['key'] == 'EFF_SP_BURN' || $cat == 'SP_BURN') {
						if ($val > 0) {
							$pa['sp'] = min($pa['msp'], $pa['sp'] + $val);
							$log .= "<span class=\"lime\">「{$cskills[$sk]['name']}」击杀汲取了{$val}点体力！</span><br>";
						} elseif ($val < 0) {
							$pa['sp'] = max(0, $pa['sp'] - abs($val));
							$log .= "<span class=\"red\">「{$cskills[$sk]['name']}」击杀体能反流，损耗了" . abs($val) . "点体力！</span><br>";
						}
					}
				}
			}
		}
	}
}

/**
 * Triggers a spontaneous random song effect without spending song soul or requiring music cards.
 */
function c37_trigger_random_song(&$data, $sk_name)
{
	global $log, $now, $db, $tablepre, $mapinfo, $noiseinfo;
	$songs = array('Alicemagic', 'Crow Song', '恋歌', '鸡肉之歌');
	$sn = $songs[array_rand($songs)];
	$pls = $data['pls'];
	$pls_name = isset($mapinfo['plsinfo'][$pls]) ? $mapinfo['plsinfo'][$pls] : '当前区域';

	$log .= "<span class=\"gold\">「{$sk_name}」错位音阶引发了共鸣，你情不自禁地大声歌唱起来！</span><br>";

	if ($sn == 'Alicemagic') {
		$log .= "♪你說過在哭泣之後應該可以破涕而笑♪<br>♪我們的旅行　我不會忘♪<br>♪施展魔法　為了不再失去　我不會說再見♪<br>♪再次踏出腳步之時　將在某一天到來♪<br>";
		if (!empty($db)) {
			$db->query("INSERT INTO {$tablepre}chat (type,`time`,send,recv,msg) VALUES ('0','$now','{$data['name']}','{$pls_name}','♪你說過在哭泣之後應該可以破涕而笑♪')");
			$db->query("UPDATE {$tablepre}players SET def=def+30 WHERE `pls`={$pls} AND hp>0 AND type=0");
		}
		$data['def'] += 30;
	} elseif ($sn == 'Crow Song') {
		$log .= "♪从这里找一条路♪<br>♪找到逃离的生路♪<br>♪奏响激烈的摇滚♪<br>♪盯紧遥远的彼方♪<br>♪在这个连呼吸都难以为继的都市中♪<br>";
		if (!empty($db)) {
			$db->query("INSERT INTO {$tablepre}chat (type,`time`,send,recv,msg) VALUES ('0','$now','{$data['name']}','{$pls_name}','♪从这里找一条路♪')");
			$db->query("UPDATE {$tablepre}players SET att=att+30 WHERE `pls`={$pls} AND hp>0 AND type=0");
		}
		$data['att'] += 30;
	} elseif ($sn == '恋歌') {
		$log .= "♪la la la la♪<br>♪la la la la♪<br>♪la la la♪<br>♪la la la la la♪<br>♪la la la ... ...♪<br>";
		if (!empty($db)) {
			$db->query("INSERT INTO {$tablepre}chat (type,`time`,send,recv,msg) VALUES ('0','$now','{$data['name']}','{$pls_name}','♪♪la la la la♪♪...')");
		}
		if (!isset($data['ss'])) $data['ss'] = 0;
		if (!isset($data['mss'])) $data['mss'] = 0;
		$data['ss'] += 20;
		$data['mss'] += 20;
		$data['rp'] = isset($data['rp']) ? $data['rp'] - 50 : -50;
	} elseif ($sn == '鸡肉之歌') {
		$log .= "♪翼失いながらも優しくて♪<br>♪今は静かに眠る这个手の中で♪<br>♪ありがとう　感謝の言葉♪<br>♪あなたは教えてくれたよ　鶏肉♪<br>";
		if (!empty($db)) {
			$db->query("INSERT INTO {$tablepre}chat (type,`time`,send,recv,msg) VALUES ('0','$now','{$data['name']}','{$pls_name}','♪♪la la la la♪♪...')");
			$chickenWep = array('wep' => '鸡肉', 'wepk' => 'wc', 'wepe' => 55, 'weps' => 55, 'wepsk' => 'z');
			if (function_exists('engine_actor_repo')) {
				engine_actor_repo()->batchPatchWhere("`pls`={$pls} AND hp>0 AND type=0", $chickenWep, $db);
			} else {
				$db->query("UPDATE {$tablepre}players SET wep='鸡肉',wepk='wc',weps=55,wepe=55,wepsk='z' WHERE `pls`={$pls} AND hp>0 AND type=0");
			}
		}
		$data['wep'] = '鸡肉';
		$data['wepk'] = 'wc';
		$data['wepe'] = 55;
		$data['weps'] = 55;
		$data['wepsk'] = 'z';
	}

	if (function_exists('addnoise')) {
		addnoise($sn, '__', $now, $pls, 0, 0, $sn);
	}
	if (function_exists('addnews')) {
		$s_title = isset($noiseinfo[$sn]) ? $noiseinfo[$sn] : $sn;
		$nick = isset($data['nick']) ? $data['nick'] : '';
		addnews($now, 'song', $data['name'], $pls_name, $s_title, $nick);
	}
}

/**
 * Triggers a random event that does not belong to the current map (with non-lethal guarantee).
 */
function c37_trigger_foreign_event(&$data, $sk_name)
{
	global $log, $mapinfo, $hp, $sp, $inf, $rp, $money, $mhp, $msp, $pls, $state;

	include_once GAME_ROOT . './include/game/event.func.php';

	$all_safe_events = array('mask_stranger', 'crash_girl', 'slip_pool', 'hammer', 'crows', 'youkai', 'pikachu', 'angel_barrage');
	$local_events = isset($mapinfo['events'][$data['pls']]) ? $mapinfo['events'][$data['pls']] : array();
	$foreign_candidates = array_diff($all_safe_events, $local_events);
	if (empty($foreign_candidates)) {
		$foreign_candidates = $all_safe_events;
	}

	$chosen_key = $foreign_candidates[array_rand($foreign_candidates)];
	$func_name = 'event_' . $chosen_key;

	$log .= "<span class=\"yellow\">「{$sk_name}」空间折叠扭曲！你触发了不属于本地图的异域突发事件！</span><br>";

	$hp = $data['hp'];
	$sp = $data['sp'];
	$inf = $data['inf'];
	$rp = isset($data['rp']) ? $data['rp'] : 0;
	$money = isset($data['money']) ? $data['money'] : 0;
	$mhp = $data['mhp'];
	$msp = $data['msp'];
	$pls = $data['pls'];
	$state = isset($data['state']) ? $data['state'] : 0;

	if (function_exists($func_name)) {
		$func_name();
	}

	// Safety net: non-lethal guarantee
	if ($hp <= 0) {
		$hp = 1;
	}

	$data['hp'] = $hp;
	$data['sp'] = $sp;
	$data['inf'] = $inf;
	$data['rp'] = $rp;
	$data['money'] = $money;
}

/**
 * Applies exploration hooks (HOOK_EXPLORE) when player moves or searches.
 */
function c37_apply_explore_events(&$data, $action = 'search')
{
	global $log, $cskills, $now, $db, $tablepre;

	if (empty($data['clbpara']['skill'])) return;

	foreach ($data['clbpara']['skill'] as $sk) {
		if (strpos($sk, 'c37_sk_') === 0 && !empty($cskills[$sk]['c37_meta'])) {
			$meta = $cskills[$sk]['c37_meta'];
			if ($meta['hook'] === 'HOOK_EXPLORE') {
				// Gate checks
				$gate = isset($meta['gate']) ? $meta['gate'] : array();
				if (!empty($gate['proc_rate']) && rand(1, 100) > $gate['proc_rate']) {
					continue;
				}
				if (!empty($gate['hp_crisis']) && $data['hp'] > $data['mhp'] * ($gate['hp_crisis'] / 100)) {
					continue;
				}

				foreach ($meta['effects'] as $eff) {
					$cat = isset($eff['category']) ? $eff['category'] : '';
					$val = c37_roll_eff_val($eff);

					// 1. Veteran Growth (att, def, mhp)
					if ($eff['key'] == 'c1_veteran_grow' || $cat == 'STAT_GROWTH') {
						if ($val > 0) {
							$stat_choice = rand(1, 3);
							if ($stat_choice == 1) {
								$data['att'] += $val;
								$log .= "<span class=\"lime\">「{$cskills[$sk]['name']}」探索中历练！攻击力提升了{$val}点！</span><br>";
							} elseif ($stat_choice == 2) {
								$data['def'] += $val;
								$log .= "<span class=\"lime\">「{$cskills[$sk]['name']}」探索中历练！防御力提升了{$val}点！</span><br>";
							} else {
								$data['mhp'] += $val;
								$data['hp'] += $val;
								$log .= "<span class=\"lime\">「{$cskills[$sk]['name']}」探索中历练！生命上限提升了{$val}点！</span><br>";
							}
						} elseif ($val < 0) {
							$loss = abs($val);
							$data['att'] = max(10, $data['att'] - $loss);
							$log .= "<span class=\"red\">「{$cskills[$sk]['name']}」探索过载疲劳！攻击力削减了{$loss}点！</span><br>";
						}
					}

					// 2. Max HP Boost (narrowed -8 ~ +10 range)
					if ($eff['key'] == 's_hp_boost' || $cat == 'MAXHP_BOOST') {
						$data['mhp'] += $val;
						$data['hp'] += $val;
						if ($val > 0) {
							$log .= "<span class=\"lime\">「{$cskills[$sk]['name']}」探索中身体发生异变，生命上限提升了{$val}点！</span><br>";
						} elseif ($val < 0) {
							$loss = abs($val);
							$data['mhp'] = max(10, $data['mhp']);
							$data['hp'] = max(1, min($data['hp'], $data['mhp']));
							$log .= "<span class=\"red\">「{$cskills[$sk]['name']}」探索中数据微幅溃散，生命上限减少了{$loss}点！</span><br>";
						}
					}

					// 3. Godsend Item
					if ($eff['key'] == 'c6_godsend_item' || $cat == 'ITEM_CREATE' || $cat == 'ITEM_GENERATE') {
						$charges_used = (int)get_skillpara($sk, 'godsend_used', $data['clbpara']);
						$max_charges = !empty($eff['max_charges']) ? $eff['max_charges'] : 3;
						if ($charges_used < $max_charges) {
							$free_slot = 0;
							for ($slot = 1; $slot <= 6; $slot++) {
								if (empty($data["itms{$slot}"])) {
									$free_slot = $slot;
									break;
								}
							}
							if ($free_slot > 0) {
								set_skillpara($sk, 'godsend_used', $charges_used + 1, $data['clbpara']);
								$cand_items = array(
									array('itm' => '◆错位数据块', 'itmk' => 'HB', 'itme' => 120, 'itms' => 2, 'itmsk' => 'Z'),
									array('itm' => '◆脉冲回流剂', 'itmk' => 'HS', 'itme' => 100, 'itms' => 3, 'itmsk' => ''),
									array('itm' => '◆乱码代码片段', 'itmk' => 'Y', 'itme' => 1, 'itms' => 1, 'itmsk' => ''),
									array('itm' => '◆破损存储卡', 'itmk' => 'HB', 'itme' => 250, 'itms' => 1, 'itmsk' => 'H')
								);
								$drawn = $cand_items[array_rand($cand_items)];
								$data["itm{$free_slot}"] = $drawn['itm'];
								$data["itmk{$free_slot}"] = $drawn['itmk'];
								$data["itme{$free_slot}"] = $drawn['itme'];
								$data["itms{$free_slot}"] = $drawn['itms'];
								$data["itmsk{$free_slot}"] = $drawn['itmsk'];
								$log .= "<span class=\"yellow\">「{$cskills[$sk]['name']}」具现出了【{$drawn['itm']}】！</span><br>";
							}
						}
					}

					// 4. Deploy Trap (3%~7% chance: 50% 捕兽夹, 40% 地雷, 10% 阔剑地雷)
					if ($eff['key'] == 'c37_deploy_trap' || $cat == 'TRAP_DEPLOY') {
						$trap_chance = ($val >= 3 && $val <= 7) ? $val : rand(3, 7);
						if (rand(1, 100) <= $trap_chance) {
							$roll_trap = rand(1, 100);
							if ($roll_trap <= 50) {
								$trap_itm = '捕兽夹';
								$trap_e = 120;
							} elseif ($roll_trap <= 90) {
								$trap_itm = '地雷';
								$trap_e = 300;
							} else {
								$trap_itm = '阔剑地雷';
								$trap_e = 550;
							}
							if (!empty($db) && !empty($data['pls']) && isset($data['pid'])) {
								$db->query("INSERT INTO {$tablepre}maptrap (itm, itmk, itme, itms, itmsk, pls) VALUES ('$trap_itm', 'TO', '$trap_e', '1', '{$data['pid']}', '{$data['pls']}')");
								$log .= "<span class=\"yellow\">「{$cskills[$sk]['name']}」空间裂隙析出，在地面成功布设了陷阱【{$trap_itm}】！</span><br>";
							}
						}
					}

					// 5. Fluctuate RP (-100 ~ +100 at 5% chance)
					if ($eff['key'] == 'c37_fluctuate_rp' || $cat == 'RP_ALTER') {
						if (rand(1, 100) <= 5) {
							$rp_delta = rand(-100, 100);
							$data['rp'] = isset($data['rp']) ? $data['rp'] + $rp_delta : $rp_delta;
							if ($rp_delta > 0) {
								$log .= "<span class=\"lime\">「{$cskills[$sk]['name']}」命运常数正向漂移，人品增加了{$rp_delta}点！</span><br>";
							} elseif ($rp_delta < 0) {
								$loss = abs($rp_delta);
								$log .= "<span class=\"red\">「{$cskills[$sk]['name']}」厄运代码纠缠，人品扣减了{$loss}点！</span><br>";
							}
						}
					}

					// 6. Make Noise (5% chance) or Noise Backfire
					if ($eff['key'] == 'c37_emit_noise' || $eff['key'] == 'EFF_BACKFIRE_NOISE' || $cat == 'NOISE_EMIT') {
						$trigger_noise = ($eff['key'] == 'EFF_BACKFIRE_NOISE') ? true : (rand(1, 100) <= 5);
						if ($trigger_noise) {
							$log .= "<span class=\"red\">「{$cskills[$sk]['name']}」在探索中爆发刺耳的高频尖叫与巨大噪音！你的方位暴露了！</span><br>";
							if (function_exists('addnoise')) {
								addnoise('F', '__', $now, $data['pls'], $data['pid'], 0, 'F');
							}
						}
					}

					// 7. Song Soul Alter (-8 ~ +10 at 10% chance)
					if ($eff['key'] == 'c37_alter_song_soul' || $cat == 'SONG_SOUL_ALTER') {
						if (rand(1, 100) <= 10) {
							$ss_delta = rand(-8, 10);
							if (!isset($data['mss'])) $data['mss'] = 0;
							if (!isset($data['ss'])) $data['ss'] = 0;
							$data['mss'] = max(0, $data['mss'] + $ss_delta);
							$data['ss'] = min($data['mss'], max(0, $data['ss'] + $ss_delta));
							if ($ss_delta > 0) {
								$log .= "<span class=\"lime\">「{$cskills[$sk]['name']}」错位音律共鸣，歌魂上限与当前歌魂增加了{$ss_delta}点！</span><br>";
							} elseif ($ss_delta < 0) {
								$loss = abs($ss_delta);
								$log .= "<span class=\"red\">「{$cskills[$sk]['name']}」杂音干扰撕裂了音轨，歌魂上限与当前歌魂降低了{$loss}点！</span><br>";
							}
						}
					}

					// 8. Exp Alter (-3 ~ +5 at 10% chance)
					if ($eff['key'] == 'c37_alter_exp' || $cat == 'EXP_ALTER') {
						if (rand(1, 100) <= 10) {
							$exp_delta = rand(-3, 5);
							if (!isset($data['exp'])) $data['exp'] = 0;
							$data['exp'] += $exp_delta;
							if ($data['exp'] < 0) $data['exp'] = 0;
							if ($exp_delta > 0) {
								$log .= "<span class=\"lime\">「{$cskills[$sk]['name']}」破译了周围逸散的数据残片，经验值增加了{$exp_delta}点！</span><br>";
								if (!empty($data['upexp']) && $data['exp'] >= $data['upexp']) {
									include_once GAME_ROOT . './include/state.func.php';
									lvlup_rev($data, $data, 1);
								}
							} elseif ($exp_delta < 0) {
								$loss = abs($exp_delta);
								$log .= "<span class=\"red\">「{$cskills[$sk]['name']}」内存紊乱导致记忆丢失，经验值减少了{$loss}点！</span><br>";
							}
						}
					}

					// 9. Summon Kindle NPC (3% chance, 0.01% 真实的火种)
					if ($eff['key'] == 'c37_summon_kindle' || $cat == 'NPC_SUMMON') {
						if (rand(1, 100) <= 3) {
							$is_real_flame = (rand(1, 10000) === 1);
							$sub = $is_real_flame ? 5 : rand(0, 4);
							$kindle_names = array(0 => '✦覆唱的篝火', 1 => '✦爱恋的埋火', 2 => '✦怜悯的永火', 3 => '✦执念的残火', 4 => '✦希望的焰火', 5 => '✦真实的火种');
							$sub_name = isset($kindle_names[$sub]) ? $kindle_names[$sub] : '种火';
							include_once GAME_ROOT . './include/system.func.php';
							addnpc(92, $sub, 1, $now, NULL, $data['pls']);
							if ($sub === 5) {
								$log .= "<span class=\"gold\">「{$cskills[$sk]['name']}」！！！虚境核心裂开，极其罕见的【✦真实的火种】被召唤至当前区域！！！</span><br>";
							} else {
								$log .= "<span class=\"yellow\">「{$cskills[$sk]['name']}」虚境裂隙微闪，一只【{$sub_name}】被召唤到了当前区域！</span><br>";
							}
						}
					}

					// 10. Radar / Mobile PC Effect (1% chance)
					if ($eff['key'] == 'c37_scan_device' || $cat == 'RADAR_PC_SCAN') {
						if (rand(1, 100) <= 1) {
							include_once GAME_ROOT . './include/game/item2.func.php';
							$device_roll = rand(1, 3);
							if ($device_roll == 1) {
								newradar(1);
								$log .= "<span class=\"lime\">「{$cskills[$sk]['name']}」错位天线接管扫描，生命探测器探明了当前区域的生命分布！</span><br>";
							} elseif ($device_roll == 2) {
								newradar(2);
								$log .= "<span class=\"gold\">「{$cskills[$sk]['name']}」广域雷达天线突发脉冲，全岛各区域生命分布已被投射！</span><br>";
							} else {
								hack();
								$log .= "<span class=\"cyan\">「{$cskills[$sk]['name']}」自动终端向幻境主控注入了黑客破解探针！</span><br>";
							}
						}
					}

					// 11. Random Song (1% chance)
					if ($eff['key'] == 'c37_sing_random' || $cat == 'RANDOM_SONG') {
						if (rand(1, 100) <= 1) {
							c37_trigger_random_song($data, $cskills[$sk]['name']);
						}
					}

					// 12. Foreign Map Event (1% chance)
					if ($eff['key'] == 'c37_foreign_event' || $cat == 'FOREIGN_EVENT') {
						if (rand(1, 100) <= 1) {
							c37_trigger_foreign_event($data, $cskills[$sk]['name']);
						}
					}

					// 13. Debuff Purge (50% clear / 50% append random debuff)
					if ($eff['key'] == 'f_heal_purge' || $cat == 'PURGE_DEBUFF' || $cat == 'DEBUFF_PURGE') {
						if (rand(1, 100) <= 50) {
							$data['inf'] = '';
							$log .= "<span class=\"lime\">「{$cskills[$sk]['name']}」异常状态完全清除！</span><br>";
						} else {
							$cand_infs = array('p' => '猛毒', 'u' => '灼伤', 'i' => '冻伤', 'e' => '麻痹', 'w' => '混乱', 'h' => '头部受伤', 'b' => '胸部受伤', 'a' => '手臂受伤', 'f' => '腿部受伤');
							$inf_key = array_rand($cand_infs);
							if (strpos($data['inf'], $inf_key) === false) {
								$data['inf'] .= $inf_key;
							}
							$log .= "<span class=\"red\">「{$cskills[$sk]['name']}」净化代码发生异常反噬，未能清除异常反而附加了「{$cand_infs[$inf_key]}」！</span><br>";
						}
					}
				}
			}
		}
	}

	if (isset($GLOBALS['pdata']) && $data === $GLOBALS['pdata']) {
		foreach (array('hp', 'mhp', 'sp', 'msp', 'ss', 'mss', 'att', 'def', 'rp', 'exp', 'rage', 'inf') as $k) {
			if (isset($data[$k])) $GLOBALS[$k] = $data[$k];
		}
	}
}

/**
 * Executes HOOK_PANEL active effects when player uses the panel skill.
 */
function c37_apply_panel_skill($sk, &$data)
{
	global $log, $cskills, $now;

	if (empty($cskills[$sk]['c37_meta'])) return false;
	$meta = $cskills[$sk]['c37_meta'];
	if ($meta['hook'] !== 'HOOK_PANEL') return false;

	$gate = isset($meta['gate']) ? $meta['gate'] : array();
	if (!empty($gate['spcost']) && $data['sp'] < $gate['spcost']) {
		$log .= "体力不足，无法编译该技能！<br>";
		return false;
	}
	if (!empty($gate['ragecost']) && $data['rage'] < $gate['ragecost']) {
		$log .= "怒气不足，无法编译该技能！<br>";
		return false;
	}

	if (!empty($gate['spcost'])) $data['sp'] -= $gate['spcost'];
	if (!empty($gate['ragecost'])) $data['rage'] -= $gate['ragecost'];

	$log .= "<span class=\"yellow\">执行「{$cskills[$sk]['name']}」面板重构编译！</span><br>";

	foreach ($meta['effects'] as $eff) {
		$val = c37_roll_eff_val($eff);
		$cat = isset($eff['category']) ? $eff['category'] : '';
		$ekey = isset($eff['key']) ? $eff['key'] : '';

		// Determine success probability
		$proc_chance = isset($eff['proc_rate']) ? $eff['proc_rate'] : 100;
		if ($ekey == 'c7_radar_pulse' || $ekey == 'c7_radar') $proc_chance = 75;
		elseif ($ekey == 'c19_redeem' || $ekey == 'c19_redeem_cln') $proc_chance = 25;
		elseif ($ekey == 'c19_woesea' || $ekey == 'c19_woesea_wth') $proc_chance = 20;
		elseif ($ekey == 'c8_assassin' || $ekey == 'c8_assassin_prc' || $ekey == 'c8_assassin_dmg') $proc_chance = 20;
		elseif ($ekey == 'c2_annihil' || $ekey == 'c2_annihil_crit') $proc_chance = 20;
		elseif ($ekey == 'c13_duel' || $ekey == 'c13_duel_arena') $proc_chance = 15;
		elseif ($ekey == 'c19_crystal' || $ekey == 'c19_crystal_shd') $proc_chance = 25;
		elseif ($ekey == 'c11_ebuy_remote') $proc_chance = 50;
		elseif ($ekey == 'c11_tutor_exp') $proc_chance = 75;
		elseif ($ekey == 'c11_merc' || $ekey == 'c11_merc_coop') $proc_chance = 35;

		if ($proc_chance < 100 && rand(1, 100) > $proc_chance) {
			$eff_name = !empty($eff['name']) ? $eff['name'] : '未知效果';
			$log .= "<span class=\"yellow\">【GZITZHEZ】「{$eff_name}」代码编译相位未对齐（成功率{$proc_chance}%），未能成功激活！</span><br>";
			continue;
		}

		// 1. Radar Pulse (75%)
		if ($ekey == 'c7_radar_pulse' || $ekey == 'c7_radar' || $cat == 'RADAR_SCAN') {
			include_once GAME_ROOT . './include/game/item2.func.php';
			newradar(2);
			$log .= "<span class=\"lime\">【GZITZHEZ】全域雷达脉冲扫描完成！</span><br>";
			continue;
		}

		// 2. RP Redeem (25%)
		if ($ekey == 'c19_redeem' || $ekey == 'c19_redeem_cln' || $cat == 'RP_CONVERT') {
			$rp_cur = isset($data['rp']) ? $data['rp'] : 0;
			if ($rp_cur > 0) {
				$gain = min(500, max(15, (int)round($rp_cur * 2)));
				$data['mhp'] += $gain;
				$data['hp'] += $gain;
				$data['rp'] = 0;
				$log .= "<span class=\"lime\">【GZITZHEZ】因果业报彻底洗练重构！清空了{$rp_cur}点RP，转化为{$gain}点永久生命上限！</span><br>";
			} else {
				$gain = 30;
				$data['mhp'] += $gain;
				$data['hp'] += $gain;
				$log .= "<span class=\"lime\">【GZITZHEZ】空无业报心相显化！永久增加了{$gain}点生命上限！</span><br>";
			}
			continue;
		}

		// 3. Woe Sea Weather Change (20%)
		if ($ekey == 'c19_woesea' || $ekey == 'c19_woesea_wth' || $cat == 'WEATHER_CHANGE') {
			global $weather, $gamevars, $pls, $wthinfo;
			$weather = 18;
			$gamevars['wth18stime'] = $now;
			$gamevars['wth18etime'] = $now + 420;
			$gamevars['wth18pid'] = $data['pid'];
			if (!empty($GLOBALS['db'])) {
				save_gameinfo();
				addnews($now, 'wthchange', $data['name'], 18, '【GZITZHEZ】错位代码');
			}
			$log .= "<span class=\"lime\">【GZITZHEZ】数据流贯通全岛大气！漫天妖精光玉轻抚拂过战场，全岛降下了持续420秒的「光玉雨」！</span><br>";
			continue;
		}

		// 4. Assassin Stance (20%)
		if ($ekey == 'c8_assassin' || $ekey == 'c8_assassin_prc' || $ekey == 'c8_assassin_dmg' || $cat == 'ASSASSIN_STANCE') {
			getclubskill('buff_assassin', $data['clbpara']);
			$log .= "<span class=\"lime\">【GZITZHEZ】身形遁入暗影断层！激活「暗杀伏击」状态（下次战斗先制抢攻并100%贯穿破防）！</span><br>";
			continue;
		}

		// 5. Annihil Stance (20%)
		if ($ekey == 'c2_annihil' || $ekey == 'c2_annihil_crit' || $cat == 'ANNIHIL_STANCE') {
			getclubskill('buff_annihil', $data['clbpara']);
			set_skillpara('buff_annihil', 'starttimes', $now, $data['clbpara']);
			$log .= "<span class=\"lime\">【GZITZHEZ】兵刃杀意全面激发！进入持续180秒的「狂澜歼灭」狂暴增幅状态！</span><br>";
			continue;
		}

		// 6. Duel Arena (15%)
		if ($ekey == 'c13_duel' || $ekey == 'c13_duel_arena' || $cat == 'DUEL_ARENA') {
			getclubskill('buff_duel', $data['clbpara']);
			set_skillpara('buff_duel', 'starttimes', $now, $data['clbpara']);
			$log .= "<span class=\"lime\">【GZITZHEZ】角斗力场在当前区域展开！进入持续120秒的「决战」状态（锁定死斗，伤害增幅50%）！</span><br>";
			continue;
		}

		// 7. Crystal Shield (25%)
		if ($ekey == 'c19_crystal' || $ekey == 'c19_crystal_shd' || $cat == 'CRYSTAL_SHIELD') {
			$slde = 350;
			getclubskill('buff_shield', $data['clbpara']);
			$cur_svar = get_skillpara('buff_shield', 'svar', $data['clbpara']);
			$new_svar = max((int)$cur_svar, $slde);
			set_skillpara('buff_shield', 'svar', $new_svar, $data['clbpara']);
			$log .= "<span class=\"lime\">【GZITZHEZ】晶体共鸣涌动！身旁凝聚起吸收{$new_svar}点伤害的晶体护盾！</span><br>";
			continue;
		}

		// 8. E-Buy Remote Airdrop (50%)
		if ($ekey == 'c11_ebuy_remote' || $cat == 'AIRDROP_SUPPLY') {
			global $gamecfg, $itm0, $itmk0, $itme0, $itms0, $itmsk0;
			$cfg = !empty($gamecfg) ? $gamecfg : 1;
			$cfgRepo = function_exists('engine_room')
				? engine_room()->getConfigRepo()
				: new \NMForce\PHPDTS\Engine\Config\ConfigRepository((int)$cfg);
			$picked = $cfgRepo->drawRandomItem('randomitem', 'itmmedium', $cfg);
			if (!$picked) {
				$picked = array('itm' => '面包', 'itmk' => 'HH', 'itme' => 50, 'itms' => 1, 'itmsk' => '');
			}
			$in = $picked['itm'];
			$ik = $picked['itmk'];
			$ie = $picked['itme'];
			$is = $picked['itms'];
			$isk = $picked['itmsk'];
			$log .= "<span class=\"lime\">【GZITZHEZ】黑客网络调度截获空投！获得稀有补给物资「{$in}」！</span><br>";
			$data['itm0'] = $itm0 = $in;
			$data['itmk0'] = $itmk0 = $ik;
			$data['itme0'] = $itme0 = $ie;
			$data['itms0'] = $itms0 = $is;
			$data['itmsk0'] = $itmsk0 = $isk;
			include_once GAME_ROOT . './include/game/itemmain.func.php';
			itemget($data);
			continue;
		}

		// 9. Tutor Exp (75%)
		if ($ekey == 'c11_tutor_exp' || $cat == 'EXP_GROWTH') {
			$exp_gain = rand(60, 120);
			$data['exp'] += $exp_gain;
			$prof_gain = (int)round($exp_gain / 2);
			foreach (array('wp', 'wk', 'wg', 'wc', 'wd', 'wf') as $sk_k) {
				$data[$sk_k] += $prof_gain;
			}
			$log .= "<span class=\"lime\">【GZITZHEZ】思维解压缩高速学习！获得{$exp_gain}点经验，全系熟练度提升{$prof_gain}点！</span><br>";
			continue;
		}

		// 10. Mercenary (35%)
		if ($ekey == 'c11_merc' || $ekey == 'c11_merc_coop' || $cat == 'SUMMON_MERC') {
			if (!empty($GLOBALS['db']) && function_exists('addnpc')) {
				include_once GAME_ROOT . './include/system.func.php';
				$merc_pid = addnpc(25, 0, 1, $now, array('clbpara' => array('mate' => array($data['pid']), 'onm' => $data['name'])), NULL, $data['pls'])[0];
			}
			$log .= "<span class=\"lime\">【GZITZHEZ】雇佣兵通讯信道握手成功！雇佣兵已空降抵达当前区域协助作战！</span><br>";
			continue;
		}

		// 11. Quantum Shield Gen (100%)
		if ($ekey == 'c7_shield_gen' || $cat == 'SHIELD_GEN') {
			$shd_val = rand(250, 500);
			getclubskill('buff_shield', $data['clbpara']);
			$cur_shd = get_skillpara('buff_shield', 'svar', $data['clbpara']);
			$new_shd = max((int)$cur_shd, $shd_val);
			set_skillpara('buff_shield', 'svar', $new_shd, $data['clbpara']);
			$log .= "<span class=\"lime\">【GZITZHEZ】量子护盾发生器启动！获得吸收{$new_shd}点伤害的护盾！</span><br>";
			continue;
		}

		// 12. Forcefield Def (100%)
		if ($ekey == 'c7_field_def') {
			$shd_val = rand(350, 700);
			getclubskill('buff_shield', $data['clbpara']);
			$cur_shd = get_skillpara('buff_shield', 'svar', $data['clbpara']);
			$new_shd = max((int)$cur_shd, $shd_val);
			set_skillpara('buff_shield', 'svar', $new_shd, $data['clbpara']);
			$log .= "<span class=\"lime\">【GZITZHEZ】超载偏转力场构建完成！护盾容量充盈至{$new_shd}点！</span><br>";
			continue;
		}

		// 13. Charge Rage (100%)
		if ($ekey == 'c9_charge_rage' || $cat == 'RAGE_CHARGE') {
			$rage_add = rand(35, 70);
			$data['rage'] = min(100, $data['rage'] + $rage_add);
			$log .= "<span class=\"lime\">【GZITZHEZ】念动回路充能！怒气恢复了{$rage_add}点！（当前怒气：{$data['rage']}）</span><br>";
			continue;
		}

		// 14. Inspire Proficiencies (100%)
		if ($ekey == 'c10_inspire_tlt' || $cat == 'PROF_GROWTH') {
			$prof_add = rand(25, 50);
			foreach (array('wp', 'wk', 'wg', 'wc', 'wd', 'wf') as $sk_k) {
				$data[$sk_k] += $prof_add;
			}
			$log .= "<span class=\"lime\">【GZITZHEZ】灵感数据涌入！全系武器熟练度永久提升了{$prof_add}点！</span><br>";
			continue;
		}

		// 15. Godeyes Scan Area Items (100%)
		if ($ekey == 'c6_godeyes_scan' || $cat == 'AREA_SCAN') {
			global $db, $tablepre;
			$cur_pls = $data['pls'];
			$items_found = array();
			if (!empty($db)) {
				$res = $db->query("SELECT itm, itme, itms FROM {$tablepre}mapitem WHERE pls = '$cur_pls' LIMIT 6");
				while ($row = $db->fetch_array($res)) {
					$items_found[] = "「{$row['itm']}」";
				}
			}
			if (!empty($items_found)) {
				$log .= "<span class=\"lime\">【GZITZHEZ】天眼雷达透视当前区域发现地面遗留物资：" . implode('、', $items_found) . "</span><br>";
			} else {
				$log .= "<span class=\"yellow\">【GZITZHEZ】天眼扫描完成，当前区域地面暂无可见物资。</span><br>";
			}
			continue;
		}

		// 16. Godsend Item (100%)
		if ($ekey == 'c6_godsend_item' || $cat == 'ITEM_GENERATE') {
			global $gamecfg, $itm0, $itmk0, $itme0, $itms0, $itmsk0;
			$cfg = !empty($gamecfg) ? $gamecfg : 1;
			$cfgRepo = function_exists('engine_room')
				? engine_room()->getConfigRepo()
				: new \NMForce\PHPDTS\Engine\Config\ConfigRepository((int)$cfg);
			$picked = $cfgRepo->drawRandomItem('randomequip', 'itemhigh', $cfg);
			if (!$picked) {
				$picked = array('itm' => '面包', 'itmk' => 'HH', 'itme' => 50, 'itms' => 1, 'itmsk' => '');
			}
			$in = $picked['itm'];
			$ik = $picked['itmk'];
			$ie = $picked['itme'];
			$is = $picked['itms'];
			$isk = $picked['itmsk'];
			$log .= "<span class=\"lime\">【GZITZHEZ】天命具现降临！凭空获得了物资「{$in}」！</span><br>";
			$data['itm0'] = $itm0 = $in;
			$data['itmk0'] = $itmk0 = $ik;
			$data['itme0'] = $itme0 = $ie;
			$data['itms0'] = $itms0 = $is;
			$data['itmsk0'] = $itmsk0 = $isk;
			include_once GAME_ROOT . './include/game/itemmain.func.php';
			itemget($data);
			continue;
		}

		// 17. Huge HP (100%)
		if ($ekey == 'c12_huge_hp') {
			$hp_add = rand(80, 200);
			$data['mhp'] += $hp_add;
			$data['hp'] += $hp_add;
			$log .= "<span class=\"lime\">【GZITZHEZ】核心体魄数据伟岸化！最大生命上限永久提升了{$hp_add}点！</span><br>";
			continue;
		}

		// MHP boost
		if ($ekey == 's_hp_boost' || $ekey == 'c12_enmity_mhp' || $cat == 'MHP_GROWTH') {
			$data['mhp'] += $val;
			$data['hp'] += $val;
			if ($val > 0) {
				$log .= "<span class=\"lime\">生命上限提升了{$val}点！</span><br>";
			} else {
				$data['mhp'] = max(10, $data['mhp']);
				$data['hp'] = max(1, min($data['hp'], $data['mhp']));
				$log .= "<span class=\"red\">核心数据反噬！生命上限削减了" . abs($val) . "点！</span><br>";
			}
			continue;
		}

		// Att boost
		if ($ekey == 's_ad_att' || $cat == 'ATT_GROWTH') {
			$data['att'] += $val;
			if ($val > 0) {
				$log .= "<span class=\"lime\">基础攻击力提升了{$val}点！</span><br>";
			} else {
				$data['att'] = max(10, $data['att']);
				$log .= "<span class=\"red\">攻击参数错位！基础攻击力削减了" . abs($val) . "点！</span><br>";
			}
			continue;
		}

		// Def boost
		if ($ekey == 's_ad_def' || $cat == 'DEF_GROWTH') {
			$data['def'] += $val;
			if ($val > 0) {
				$log .= "<span class=\"lime\">基础防御力提升了{$val}点！</span><br>";
			} else {
				$data['def'] = max(10, $data['def']);
				$log .= "<span class=\"red\">防御力场溢出！基础防御力削减了" . abs($val) . "点！</span><br>";
			}
			continue;
		}

		// Full Heal
		if ($ekey == 'f_heal_full' || $cat == 'HEAL_FULL') {
			if ($val > 0) {
				$data['hp'] = $data['mhp'];
				$data['sp'] = $data['msp'];
				$log .= "<span class=\"lime\">全状态完全愈合恢复！</span><br>";
			} else {
				$dmg = (int)round($data['mhp'] * (abs($val) / 100));
				$data['hp'] = max(1, $data['hp'] - $dmg);
				$log .= "<span class=\"red\">自愈力场逆流！对自身造成了{$dmg}点真实伤害！</span><br>";
			}
			continue;
		}

		// Purge debuffs (50% clear / 50% append random debuff)
		if ($ekey == 'f_heal_purge' || $cat == 'PURGE_DEBUFF' || $cat == 'DEBUFF_PURGE') {
			if (rand(1, 100) <= 50) {
				$data['inf'] = '';
				$log .= "<span class=\"lime\">异常状态完全清除！</span><br>";
			} else {
				$cand_infs = array('p' => '猛毒', 'u' => '灼伤', 'i' => '冻伤', 'e' => '麻痹', 'w' => '混乱', 'h' => '头部受伤', 'b' => '胸部受伤', 'a' => '手臂受伤', 'f' => '腿部受伤');
				$inf_key = array_rand($cand_infs);
				if (strpos($data['inf'], $inf_key) === false) {
					$data['inf'] .= $inf_key;
				}
				$log .= "<span class=\"red\">【GZITZHEZ】净化代码发生异常反噬，未能清除异常反而附加了「{$cand_infs[$inf_key]}」！</span><br>";
			}
			continue;
		}
	}

	if (isset($GLOBALS['pdata']) && $data === $GLOBALS['pdata']) {
		foreach (array('hp', 'mhp', 'sp', 'msp', 'ss', 'mss', 'att', 'def', 'rp', 'exp', 'rage', 'inf', 'wp', 'wk', 'wg', 'wc', 'wd', 'wf') as $k) {
			if (isset($data[$k])) $GLOBALS[$k] = $data[$k];
		}
	}
	return true;
}

/**
 * Draws (compiles) a new stitched skill into an empty Club 37 slot (1..7), spending 1 skill point.
 */
function c37_draw_slot($slot_key, &$data)
{
	global $log, $cskills, $now;

	if ($data['club'] != 37) {
		$log .= "你不是该社团成员，无法编译技能！<br>";
		return false;
	}

	if (!preg_match('/^c37_sk_([1-7])$/', $slot_key)) {
		$log .= "无效的技能插槽！<br>";
		return false;
	}

	if (!empty($data['clbpara']['c37_skills'][$slot_key])) {
		$log .= "该插槽已有技能，请使用重构！<br>";
		return false;
	}

	if ($data['skillpoint'] < 1) {
		$log .= "技能点不足，编译新技能需要消耗1点技能点！<br>";
		return false;
	}

	$data['skillpoint'] -= 1;
	$new_skill = c37_stitch_skill($data['lvl']);

	$data['clbpara']['c37_skills'][$slot_key] = $new_skill;

	if (empty($data['clbpara']['skill']) || !in_array($slot_key, $data['clbpara']['skill'])) {
		$data['clbpara']['skill'][] = $slot_key;
	}

	c37_inject_skills($data);

	$log .= "<span class=\"yellow\">【GZITZHEZ】数据流注入完成！成功在插槽「{$slot_key}」编译获得了全新技能「{$new_skill['name']}」！</span><br>";
	if (!empty($GLOBALS['db']) && !empty($data['name'])) {
		addnews($now, 'c37_draw', $data['name'], $new_skill['name']);
	}
	if (isset($GLOBALS['pdata']) && $data === $GLOBALS['pdata']) {
		$GLOBALS['skillpoint'] = $data['skillpoint'];
	}

	return true;
}

/**
 * Recompiles (rerolls) a stitched skill slot for Club 37, spending 1 skill point.
 */
function c37_recompile_slot($slot_key, &$data)
{
	global $log, $cskills, $now;

	if ($data['club'] != 37) {
		$log .= "你不是该社团成员，无法重构技能！<br>";
		return false;
	}

	if (empty($data['clbpara']['c37_skills'][$slot_key])) {
		$log .= "指定的技能插槽不存在！<br>";
		return false;
	}

	if ($data['skillpoint'] < 1) {
		$log .= "技能点不足，重新编译需要消耗1点技能点！<br>";
		return false;
	}

	$data['skillpoint'] -= 1;
	$new_skill = c37_stitch_skill($data['lvl']);

	$old_name = isset($cskills[$slot_key]['name']) ? $cskills[$slot_key]['name'] : ($data['clbpara']['c37_skills'][$slot_key]['name'] ?? $slot_key);
	$data['clbpara']['c37_skills'][$slot_key] = $new_skill;
	c37_inject_skills($data);

	$log .= "<span class=\"yellow\">【GZITZHEZ】技能插槽已被重新编译！原技能「{$old_name}」被覆写为「{$new_skill['name']}」！</span><br>";
	if (!empty($GLOBALS['db']) && !empty($data['name'])) {
		addnews($now, 'c37_recompile', $data['name'], $new_skill['name']);
	}
	if (isset($GLOBALS['pdata']) && $data === $GLOBALS['pdata']) {
		$GLOBALS['skillpoint'] = $data['skillpoint'];
	}

	return true;
}

