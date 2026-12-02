<?php

if (!defined('IN_GAME')) {
	exit('Access Denied');
}

# Club 37 ("GZITZHEZ") Glitch & Mojibake Character Dictionary
# Authentic encoding error characters (UTF-8 <-> GBK/GB18030, Latin-1, Shift-JIS),
# Type 92 Flame Cipher alphabet, and memory corrupt tokens.

global $c37_glitch_dict;

$c37_glitch_dict = array(
	// 1. Classic Chinese Mojibake (UTF-8 bytes decoded as GBK / GB18030)
	'cn_iconic' => array(
		'锟斤拷', '烫烫烫', '屯屯屯', '锘', '锟', '斤', '拷', '烫', '屯'
	),

	// High-frequency GBK-decoded UTF-8 characters
	'cn_chars' => array(
		'閿', '欒', '', '绯', '荤', '粺', '寮', '哄', '寲', '浠', 'ｇ', '爜',
		'鏂', '', '', '鏍', '稿', '績', '閲', '嶆', '瀯', '鍧', '嶇', '缉',
		'瓒', '呴', '', '宕', '╂', '簝', '涔', '辩', '鏀', '诲', '嚮', '闃',
		'插', '尽', '鐢', '熷', '懡', '澶', '嶆', '椿', '鎬', '掓', '皵', '鍙',
		'嶅', '櫖', '鏁', '版', '嵁', '绉', '嶇', '伀', '娈', '嬬', '墖', '婧',
		'㈠', '嚭', '鏈', '', '煡', '鐮', '存', '崯', '鍐', '呭', '瓨', '閲',
		'婃', '斁', '瑕', '嗗', '啓', '铏', '氭', '棤', '涓', '鎴', '鐨', '鏄',
		'鍦', '鏈', '杩', '浜', '浣', '鍛', '楠', '灏', '甯', '骞', '搴', '寤',
		'褰', '寰', '蹇', '鎭', '鎯', '鎰'
	),

	// Words formed by real UTF-8 Chinese words misread as GBK
	'cn_words' => array(
		'閿欒', // 错误
		'绯荤粺', // 系统
		'寮哄寲', // 强化
		'浠ｇ爜', // 代码
		'鏂', // 断裂
		'鏍稿績', // 核心
		'閲嶆瀯', // 重构
		'鍧嶇缉', // 坍缩
		'瓒呴', // 超频
		'宕╂簝', // 崩溃
		'涔辩爜', // 乱码
		'鏀诲嚮', // 攻击
		'闃插尽', // 防御
		'鐢熷懡', // 生命
		'澶嶆椿', // 复活
		'鎬掓皵', // 怒气
		'鍙嶅櫖', // 反噬
		'鏁版嵁', // 数据
		'绉嶇伀', // 种火
		'娈嬬墖', // 残片
		'婧㈠嚭', // 溢出
		'鏈煡', // 未知
		'鐮存崯', // 破损
		'鍐呭瓨', // 内存
		'閲婃斁', // 释放
		'瑕嗗啓', // 覆写
		'铏氭棤', // 虚无
		'瀹堟姢'  // 守护
	),

	// 2. Western Mojibake (UTF-8 bytes decoded as ISO-8859-1 / Windows-1252)
	'latin_chars' => array(
		'æ', 'è', 'é', 'ê', 'ë', 'ì', 'î', 'ñ', 'ò', 'ó', 'ô', 'õ', 'ø', 'ù', 'ú', 'û', 'ü', 'ý', 'ÿ',
		'À', 'Á', 'Â', 'Ã', 'Ä', 'Å', 'Æ', 'Ç', 'È', 'É', 'Ê', 'Ë', 'Î', 'Ð', 'Ñ', 'Ò', 'Ó', 'Ô', 'Õ', 'Ö', 'Ø', 'Ù', 'Ú', 'Û', 'Ü', 'Ý', 'Þ', 'ß',
		'§', '¶', '°', '±', '²', '³', 'µ', '·', '¹', 'º', '»', '¼', '½', '¾', '×', '÷', '¿', '¡', '¤'
	),

	'latin_fragments' => array(
		'Ã©', 'â€™', 'Ã¥', 'Ã¤', 'Ã¨', 'Ã§', 'Ã¢', 'Ã®', 'â‚¬', 'â„¢',
		'æŠ€èƒ½', 'å¼ºåŒ–', 'ç³»ç»Ÿ', 'é”™è¯¯', 'è‡´å‘½', 'æ ¸å¿ƒ',
		'å®ˆæŠ¤', 'æº¢å‡º', 'æœªçŸ¥', 'ä»£ç ', 'æ–­è£‚', 'å†…å­˜'
	),

	// 3. Japanese Shift-JIS Mojibake
	'jp_chars' => array(
		'繧', '縺', '繝', '縹', '縲', '綛', '郢', '隴', '貊', '驛', '譎', '遨', '遯', '譁', '鬯',
		'ﾃ', 'ﾄ', 'ｶ', 'ｻ', 'ｼ', 'ｽ', 'ｾ', 'ｿ', 'ﾀ', 'ﾁ', 'ﾂ', 'ｯ', 'ｭ'
	),

	'jp_words' => array(
		'繧ｨ繝ｩ繝ｼ', // エラー (Error)
		'繝・・繧ｿ', // データ (Data)
		'繧ｷ繧ｹ繝', // システム (System)
		'繝｡繝｢繝ｪ', // メモリ (Memory)
		'繧ｳ繝ｼ繝', // コード (Code)
		'繝悶Ξ繧､繧' // ブレイク (Break)
	),

	// 4. Type 92 Flame Cipher Alphabet (Greek & Cyrillic)
	'flame_upper' => array(
		'A' => 'Α', 'B' => 'Η', 'C' => 'Λ', 'D' => 'Ρ', 'E' => 'Ψ', 'F' => 'Ω', 'G' => 'Μ',
		'H' => 'Д', 'I' => 'В', 'J' => 'Ξ', 'K' => 'Ё', 'L' => 'Й', 'M' => 'П', 'N' => 'Х',
		'O' => 'Ж', 'P' => 'Ы', 'Q' => 'К', 'R' => 'Т', 'S' => 'Ц', 'T' => 'Щ', 'U' => 'И',
		'V' => 'Л', 'W' => 'О', 'X' => 'Ф', 'Y' => 'Δ', 'Z' => 'Θ'
	),

	'flame_lower' => array(
		'a' => 'α', 'b' => 'η', 'c' => 'λ', 'd' => 'ρ', 'e' => 'ψ', 'f' => 'ω', 'g' => 'μ',
		'h' => 'д', 'i' => 'в', 'j' => 'ξ', 'k' => 'ё', 'l' => 'й', 'm' => 'п', 'n' => 'х',
		'o' => 'ж', 'p' => 'ы', 'q' => 'к', 'r' => 'т', 's' => 'ц', 't' => 'щ', 'u' => 'и',
		'v' => 'л', 'w' => 'о', 'x' => 'ф', 'y' => 'δ', 'z' => 'θ'
	),

	// 5. Memory, Hex & Control Tokens
	'hex_tokens' => array(
		'0x00', '0xFF', '0xCC', '0xCD', '0xFE', '0xAB', '0x7F', '0x80',
		'0xEFBFBD', '0xDEADBEEF', '0x00000000', '0xFFFFFFFF',
		'NULL', 'NaN', 'NIL', 'UNDEF', '[ERR_PTR]', '[SEGFAULT]',
		'[OVERFLOW]', '[CORRUPT]', '[STACK_OVF]', '[DIV_0]'
	),

	// 6. Block & Glitch Visual Glyphs
	'block_glyphs' => array(
		'█', '▓', '▒', '░', '■', '▀', '▄', '▌', '▐', ''
	),

	// 7. Brackets & Glitch Delimiters
	'delimiters' => array(
		array('«', '»'),
		array('〔', '〕'),
		array('§', '§'),
		array('‡', '‡'),
		array('【', '】'),
		array('『', '』'),
		array('<', '>'),
		array('[', ']')
	),

	// 8. Club & Skill Root Mojibake (Authentic GBK & Shift-JIS transformations of source clubs & skills)
	'club_roots' => array(
		1 => array('gbk' => array('鏍兼枟', '鏍', '枟', '兼'), 'sjis' => array('繝輔ぃ', '繧､繧ｿ', '繝ｼ')),    // 格斗 / Fighter
		2 => array('gbk' => array('瑙佸垏', '瑙', '垏', '佸'), 'sjis' => array('繧ｹ繝ｩ', '繝･')),            // 见切 / Slash
		3 => array('gbk' => array('鐬勫噯', '鐬', '噯', '勫'), 'sjis' => array('繧ｹ繝翫', '繝')),            // 瞄准 / Snipe
		4 => array('gbk' => array('鐙欏嚮', '鐙', '嚮', '欏'), 'sjis' => array('繧ｭ繝ｫ', '繧ｭ', '繝ｫ')),     // 狙击 / Kill
		5 => array('gbk' => array('鐖嗙牬', '鐖', '牬', '嗙'), 'sjis' => array('繝懊Β', '繝懊', 'Β')),         // 爆破 / Bomb
		6 => array('gbk' => array('绁炲湥', '绁', '湥', '炲'), 'sjis' => array('繝帙', '繝ｪ繝ｼ')),            // 神圣 / Holy
		7 => array('gbk' => array('缁撶晫', '缁', '晫', '撶'), 'sjis' => array('繧ｷ繝ｼ', '繝ｫ繝')),            // 结界 / Shield
		8 => array('gbk' => array('鏆楁潃', '鏆', '潃', '楁'), 'sjis' => array('繧｢繧ｵ', '繧ｷ繝ｳ')),          // 暗杀 / Assassin
		9 => array('gbk' => array('鎶曟幏', '鎶', '幏', '曟'), 'sjis' => array('繧ｹ繝ｭ', '繝ｼ')),            // 投掷 / Throw
		10 => array('gbk' => array('姝岄瓊', '姝', '瓊', '岄'), 'sjis' => array('繧ｽ繝ｳ', '繧ｰ')),            // 歌魂 / Song
		11 => array('gbk' => array('鐙傛毚', '鐙', '毚', '傛'), 'sjis' => array('繝舌', '繧ｵ繧ｯ')),            // 狂暴 / Berserk
		12 => array('gbk' => array('閲嶈', '閲', '', '嶈'), 'sjis' => array('繧｢繝ｼ', '繝槭')),            // 重装 / Armor
		13 => array('gbk' => array('鎷拳硶', '鎷', '硶'), 'sjis' => array('繝翫ャ', '繧ｯ繝ｫ')),                // 拳法 / Knuckle
		14 => array('gbk' => array('蹇靛姩', '蹇', '姩', '靛'), 'sjis' => array('繧ｵ繧､', '繧ｳ')),            // 念动 / Psycho
		15 => array('gbk' => array('榛戝', '榛', '', '瑕嗗啓', '瑕', '啓'), 'sjis' => array('繝上ャ', '繧ｫ繝ｼ')), // 黑客 / 覆写
		16 => array('gbk' => array('闄烽槺', '闄', '槺', '烽'), 'sjis' => array('繝医Λ')),                    // 陷阱 / Trap
		17 => array('gbk' => array('钀岀墿', '钀', '墿', '岀'), 'sjis' => array('繧ｭ繝｣', '繝?ヨ')),          // 萌物 / Cat
		18 => array('gbk' => array('鐐奸噾', '鐐', '噾', '奸'), 'sjis' => array('繧｢繝ｫ', '繧ｱ繝')),          // 炼金 / Alchemy
		19 => array('gbk' => array('宸尰', '宸', '尰'), 'sjis' => array('繝偵', '繝ｩ繝ｼ')),                    // 巫医 / Healer
		's_hp' => array('gbk' => array('鐢熷懡', '鐢', '懡', '熷'), 'sjis' => array('繝ｩ繧､', '繝')),        // 生命 / Life
		's_ad' => array('gbk' => array('鏀婚槻', '鏀', '槻', '寮哄寲', '寮', '寲'), 'sjis' => array('繝代Ρ', '繝ｼ')), // 攻防 / 强化
		'f_heal' => array('gbk' => array('鑷剤', '鑷', '剤', '鎰堝悎', '鎰', '悎'), 'sjis' => array('繝偵?繝ｫ')), // 自愈 / 愈合
		'backfire' => array('gbk' => array('鍙嶅櫖', '鍙', '櫖', '杩囪浇', '杩', '浇'), 'sjis' => array('繧ｨ繝ｩ繝ｼ', '繧ｨ')), // 反噬 / 过载
		'npc' => array('gbk' => array('绉嶇伀', '绉', '伀', '铏氬', '铏', ''), 'sjis' => array('繧ｷ繝ｼ', '繝'))      // 种火 / 虚境
	)
);

