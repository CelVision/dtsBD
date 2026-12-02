<?php

declare(strict_types=1);

namespace NMForce\PHPDTS\Engine\Config;

/**
 * Schema-driven admin editor backend for all 9 normalized `gamedata/config/*.json` domains.
 * Supports flat arrays, keyed dictionaries, nested slot maps, and aligned multi-array matrices
 * while preserving untouched metadata, partial-page edits, and strict JSON numeric/string types.
 */
class JsonConfigEditor
{
    /** @return array<string, array<string, mixed>> */
    public static function domainRegistry(): array
    {
        return [
            'loot_pools' => [
                'label' => '随机奖池与开局补给 (loot_pools)',
                'desc' => '5 个平铺奖池 (flat_pools) 与 12 组分级抽卡/补给池 (tiered_pools)',
                'flat_labels' => [
                    'box' => '礼品盒/宝箱随机池 (box)',
                    'present' => '礼物盒随机池 (present)',
                    'fy' => '风祭奖池 (fy)',
                    'stitem' => '开局自带基础道具 (stitem)',
                    'stwep' => '开局随机武器保底 (stwep)',
                ],
                'tiered_labels' => [
                    'randomitem' => '随机道具抽取池 (randomitem)',
                    'randomequip' => '开局/补给装备分层池 (randomequip)',
                    'randomFS' => '篝火礼盒池 (randomFS)',
                    'randomFSW' => '篝火整蛊池 (randomFSW)',
                    'random00' => '黑白盒全类型随机池 (random00)',
                    'randomO1' => '进阶防具箱池 (randomO1)',
                    'randomWP' => '殴系武器随机池 (randomWP)',
                    'randomWK' => '斩系武器随机池 (randomWK)',
                    'randomWG' => '射系武器随机池 (randomWG)',
                    'randomWC' => '投系武器随机池 (randomWC)',
                    'randomWD' => '爆系武器随机池 (randomWD)',
                    'randomWF' => '灵系武器随机池 (randomWF)',
                ],
            ],
            'shop_catalog' => [
                'label' => '商店商品目录 (shop_catalog)',
                'desc' => '开局初始化至 {$tablepre}shopitem 的全部商店商品条目（支持类目筛选）',
                'default_subpool' => 'items',
                'sections' => [
                    'items' => '商品总表 (items)',
                ],
            ],
            'special_craft' => [
                'label' => '同调/超量/武器变形 (special_craft)',
                'desc' => 'synitem（同调合成）、overlay（超量合成）与 wepchange（武器变形）',
                'sections' => [
                    'synitem' => '同调合成配方 (synitem)',
                    'overlay' => '超量召唤配方 (overlay)',
                    'wepchange' => '武器变形映射 (wepchange)',
                ],
            ],
            'mixitem' => [
                'label' => '普通道具合成配方 (mixitem)',
                'desc' => '常规合成表 recipes（支持按合成类别筛选与分页编辑）',
                'default_subpool' => 'recipes',
                'sections' => [
                    'recipes' => '常规合成配方列表 (recipes)',
                ],
            ],
            'setitems' => [
                'label' => '套装定义与部件映射 (setitems)',
                'desc' => 'set_items_info（套装效果门槛）与 set_items（各部位对应套装）',
                'sections' => [
                    'sets' => '套装基础定义 (set_items_info)',
                    'parts' => '套装装备部件映射 (set_items)',
                ],
            ],
            'audio' => [
                'label' => '背景音乐与曲集 (audio)',
                'desc' => '全局音量/默认曲集标量参数与 BGM 曲目、曲集、地图/事件触发配置',
                'sections' => [
                    'bgmlist' => 'BGM 曲目清单 (bgmlist)',
                    'bgmbook' => '曲集编排 (bgmbook)',
                    'pls_bgm' => '地图触发曲集 (pls_bgm)',
                    'event_bgm' => '事件触发曲集 (event_bgm)',
                ],
            ],
            'club21' => [
                'label' => '码语行人配置 (club21)',
                'desc' => '代码片段提取消耗、名称词条分级池与强化倍率参数',
                'sections' => [
                    'itmsk_extract_rate' => '属性代码提取消耗 (itmsk_extract_rate)',
                    'fragments' => '名称词条候选池 (item_name_fragment_list)',
                    'tier_rates' => '词条分级数量与倍率 (fragment_rates)',
                ],
            ],
            'elementmix' => [
                'label' => '元素大师配方与系数 (elementmix)',
                'desc' => '元素拆解倍率、固定配方、主/次特征融合公式与提示纸条',
                'sections' => [
                    'emix_fixlist' => '固定元素配方 (emix_fixlist)',
                    'dommix_list' => '主特征组合公式 (dommix_list)',
                    'submix_list' => '次要特征组合公式 (submix_list)',
                    'split_itmk_r' => '道具类别拆解系数 (split_itmk_r)',
                    'split_itmsk_fix' => '属性词条拆解价值 (split_itmsk_fix)',
                    'split_itm_fix' => '特定道具定点分解 (split_itm_fix)',
                    'emix_slip' => '提示纸条文案 (emix_slip)',
                ],
            ],
            'combatcfg' => [
                'label' => '战斗系数与环境修正 (combatcfg)',
                'desc' => '武器系参数矩阵、属性攻击参数、天气/姿态/策略/地形修正系数',
                'sections' => [
                    'wep_rates' => '武器系基础数值矩阵 (9系)',
                    'ex_rates' => '属性攻击伤害与异常矩阵 (8系)',
                    'weather_mod' => '天气修正矩阵 (0~18)',
                    'pose_mod' => '作战姿态修正矩阵 (0~7)',
                    'tactic_mod' => '应战策略修正矩阵 (0~4)',
                    'pls_mod' => '地图场景修正矩阵 (0~34)',
                ],
            ],
            'spawn_rules' => [
                'label' => 'NPC刷怪与快速抽图规则 (spawn_rules)',
                'desc' => '全局 game_maps_mode 抽图配方、npc_spawn_config(init/add) 与 npc_sub_pls；保存后自动重编译 gameresource_x.php',
                'sections' => [
                    'init' => '开局NPC刷新规则 (npc_spawn_config.init)',
                    'add' => '动态NPC召唤规则 (npc_spawn_config.add)',
                    'sub_pls' => '特定NPC固定子地点覆盖 (npc_sub_pls)',
                ],
            ],
            'npc_dict' => [
                'label' => 'NPC进化映射与数值概览 (npc_dict)',
                'desc' => '编辑 npc_evolve 进化映射及NPC基础属性总览（109字段完整装备/技能请前往 admin.php?mode=npcdictmng）',
                'sections' => [
                    'evolve' => 'NPC进化映射表 (npc_evolve)',
                    'templates' => 'NPC基础数值概览 (npcdict)',
                ],
            ],
        ];
    }

    /** @return array<int, array<string, mixed>> */
    public static function schemaColumns(string $schemaName): array
    {
        switch ($schemaName) {
            case 'shop_item':
                return [
                    ['key' => 'kind', 'label' => '类目', 'type' => 'int', 'size' => 4],
                    ['key' => 'num', 'label' => '库存', 'type' => 'int', 'size' => 4],
                    ['key' => 'price', 'label' => '价格', 'type' => 'int', 'size' => 6],
                    ['key' => 'area', 'label' => '禁区', 'type' => 'int', 'size' => 4],
                    ['key' => 'itm', 'label' => '物品名', 'type' => 'string', 'size' => 20],
                    ['key' => 'itmk', 'label' => '类别', 'type' => 'string', 'size' => 6],
                    ['key' => 'itme', 'label' => '效果', 'type' => 'numstr', 'size' => 6, 'allowInf' => false],
                    ['key' => 'itms', 'label' => '耐久', 'type' => 'numstr', 'size' => 6, 'allowInf' => true],
                    ['key' => 'itmsk', 'label' => '属性', 'type' => 'string', 'size' => 8],
                ];
            case 'synitem':
                return [
                    ['key' => 'itm', 'label' => '产物名', 'type' => 'string', 'size' => 22, 'group' => 'result'],
                    ['key' => 'itmk', 'label' => '类别', 'type' => 'string', 'size' => 6, 'group' => 'result'],
                    ['key' => 'itme', 'label' => '效果', 'type' => 'numstr', 'size' => 6, 'group' => 'result', 'allowInf' => false],
                    ['key' => 'itms', 'label' => '耐久', 'type' => 'numstr', 'size' => 6, 'group' => 'result', 'allowInf' => true],
                    ['key' => 'itmsk', 'label' => '属性', 'type' => 'string', 'size' => 8, 'group' => 'result'],
                    ['key' => 'star', 'label' => '星数', 'type' => 'int', 'size' => 4],
                    ['key' => 'req_tuner', 'label' => '指定调整/素材', 'type' => 'string', 'size' => 18],
                    ['key' => 'req_materials', 'label' => '额外素材(逗号分隔)', 'type' => 'list', 'size' => 18],
                ];
            case 'overlay':
                return [
                    ['key' => 'itm', 'label' => '产物名', 'type' => 'string', 'size' => 24, 'group' => 'result'],
                    ['key' => 'itmk', 'label' => '类别', 'type' => 'string', 'size' => 6, 'group' => 'result'],
                    ['key' => 'itme', 'label' => '效果', 'type' => 'numstr', 'size' => 6, 'group' => 'result', 'allowInf' => false],
                    ['key' => 'itms', 'label' => '耐久', 'type' => 'numstr', 'size' => 6, 'group' => 'result', 'allowInf' => true],
                    ['key' => 'itmsk', 'label' => '属性', 'type' => 'string', 'size' => 8, 'group' => 'result'],
                    ['key' => 'star', 'label' => '阶级', 'type' => 'int', 'size' => 4],
                    ['key' => 'material_count', 'label' => '素材数', 'type' => 'int', 'size' => 4],
                ];
            case 'wepchange':
                return [
                    ['key' => 'from', 'label' => '源武器名', 'type' => 'string', 'size' => 20],
                    ['key' => 'to', 'label' => '变形后名', 'type' => 'string', 'size' => 20],
                    ['key' => 'itmk', 'label' => '类别', 'type' => 'string', 'size' => 6],
                    ['key' => 'itme', 'label' => '效果', 'type' => 'numstr', 'size' => 6, 'allowInf' => false],
                    ['key' => 'itms', 'label' => '耐久', 'type' => 'numstr', 'size' => 6, 'allowInf' => true],
                    ['key' => 'itmsk', 'label' => '属性', 'type' => 'string', 'size' => 8],
                ];
            case 'mixrecipe':
                return [
                    ['key' => 'class', 'label' => '类别', 'type' => 'string', 'size' => 7],
                    ['key' => 'stuff', 'label' => '材料(逗号分隔)', 'type' => 'list', 'size' => 28],
                    ['key' => 'itm', 'label' => '产物名', 'type' => 'string', 'size' => 20, 'group' => 'result'],
                    ['key' => 'itmk', 'label' => '类型', 'type' => 'string', 'size' => 6, 'group' => 'result'],
                    ['key' => 'itme', 'label' => '效果', 'type' => 'numstr', 'size' => 6, 'group' => 'result', 'allowInf' => false],
                    ['key' => 'itms', 'label' => '耐久', 'type' => 'numstr', 'size' => 6, 'group' => 'result', 'allowInf' => true],
                    ['key' => 'itmsk', 'label' => '属性', 'type' => 'string', 'size' => 8, 'group' => 'result'],
                    ['key' => 'karma1', 'label' => 'karma1', 'type' => 'optstr', 'size' => 5],
                    ['key' => 'karma2', 'label' => 'karma2', 'type' => 'optstr', 'size' => 5],
                ];
            case 'set_info':
                return [
                    ['key' => 'id', 'label' => '套装ID', 'type' => 'string', 'size' => 8],
                    ['key' => 'name', 'label' => '套装名称', 'type' => 'string', 'size' => 18],
                    ['key' => 'active_min', 'label' => '最少件数', 'type' => 'int', 'size' => 5],
                    ['key' => 'active_max', 'label' => '满配件数', 'type' => 'int', 'size' => 5],
                ];
            case 'set_part':
                return [
                    ['key' => 'slot', 'label' => '部位(wep/arb/arh/ara/arf/art)', 'type' => 'string', 'size' => 8],
                    ['key' => 'itm', 'label' => '装备名', 'type' => 'string', 'size' => 24],
                    ['key' => 'set_id', 'label' => '所属套装ID', 'type' => 'string', 'size' => 10],
                ];
            case 'bgm_track':
                return [
                    ['key' => 'id', 'label' => '编号', 'type' => 'int', 'size' => 4],
                    ['key' => 'name', 'label' => '曲名', 'type' => 'string', 'size' => 30],
                    ['key' => 'url', 'label' => '音频URL', 'type' => 'string', 'size' => 44],
                    ['key' => 'type', 'label' => 'MIME', 'type' => 'string', 'size' => 12],
                ];
            case 'bgm_book':
                return [
                    ['key' => 'key', 'label' => '曲集名', 'type' => 'string', 'size' => 16],
                    ['key' => 'tracks', 'label' => '曲目ID(逗号分隔)', 'type' => 'intlist', 'size' => 34],
                ];
            case 'key_strlist':
                return [
                    ['key' => 'key', 'label' => '触发键', 'type' => 'string', 'size' => 14],
                    ['key' => 'books', 'label' => '曲集列表(逗号分隔)', 'type' => 'list', 'size' => 32],
                ];
            case 'kv_int':
                return [
                    ['key' => 'key', 'label' => '属性代码', 'type' => 'string', 'size' => 8],
                    ['key' => 'val', 'label' => '提取倍率', 'type' => 'int', 'size' => 10],
                ];
            case 'club21_frag':
                return [
                    ['key' => 'tier', 'label' => '等级(0~3)', 'type' => 'int', 'size' => 6],
                    ['key' => 'fragment', 'label' => '字段文本', 'type' => 'string', 'size' => 24],
                ];
            case 'club21_tier_rate':
                return [
                    ['key' => 'tier', 'label' => '等级', 'type' => 'int', 'size' => 4, 'readonly' => true],
                    ['key' => 'rate', 'label' => '强化倍率', 'type' => 'float', 'size' => 8],
                    ['key' => 'avail_num', 'label' => '每局抽取数', 'type' => 'int', 'size' => 8],
                ];
            case 'emix_fix':
                return [
                    ['key' => 'stuff_pairs', 'label' => '元素配比(元素ID:数量,...)', 'type' => 'string', 'size' => 26],
                    ['key' => 'itm', 'label' => '产物名', 'type' => 'string', 'size' => 18],
                    ['key' => 'itmk', 'label' => '类型', 'type' => 'string', 'size' => 6],
                    ['key' => 'itme', 'label' => '效果', 'type' => 'numstr', 'size' => 6, 'allowInf' => false],
                    ['key' => 'itms', 'label' => '耐久', 'type' => 'numstr', 'size' => 6, 'allowInf' => true],
                    ['key' => 'itmsk', 'label' => '属性', 'type' => 'string', 'size' => 6],
                ];
            case 'emix_combo':
                return [
                    ['key' => 'stuff', 'label' => '需求特征(逗号分隔)', 'type' => 'list', 'size' => 28],
                    ['key' => 'result', 'label' => '合成结果代码', 'type' => 'string', 'size' => 8],
                    ['key' => 'obbs', 'label' => '成功率%(留空100%)', 'type' => 'optint', 'size' => 8],
                ];
            case 'kv_float':
                return [
                    ['key' => 'key', 'label' => '道具类别', 'type' => 'string', 'size' => 10],
                    ['key' => 'val', 'label' => '拆解系数', 'type' => 'float', 'size' => 10],
                ];
            case 'kv_mixed':
                return [
                    ['key' => 'key', 'label' => '键名', 'type' => 'string', 'size' => 18],
                    ['key' => 'val', 'label' => '值(数字/文本/JSON)', 'type' => 'mixedjson', 'size' => 46],
                ];
            case 'emix_slip_row':
                return [
                    ['key' => 'key', 'label' => '序号', 'type' => 'int', 'size' => 4],
                    ['key' => 'val', 'label' => '纸条文本 (支持 HTML)', 'type' => 'string', 'size' => 80],
                ];
            case 'combat_wep':
                return self::matrixColumns('武器系', 'key', [
                    'counter_obbs' => '反击%',
                    'rangeinfo' => '射程',
                    'hitrate_obbs' => '基础命中%',
                    'hitrate_max_obbs' => '上限命中%',
                    'hitrate_r' => '熟练命中系数',
                    'dmg_fluc' => '波动%',
                    'skill_dmg' => '熟练伤害系数',
                    'infobbs' => '致伤%',
                    'wepimprate' => '损毁%',
                    'def_kind' => '防御系',
                ]);
            case 'combat_ex':
                return self::matrixColumns('属性', 'key', [
                    'ex_base_dmg' => '基础伤',
                    'ex_max_dmg' => '上限伤',
                    'ex_wep_dmg' => '武器参数',
                    'ex_skill_dmg' => '熟练参数',
                    'ex_dmg_fluc' => '波动%',
                    'ex_inf_r' => '异常率%',
                    'ex_max_inf_r' => '异常上限%',
                    'ex_skill_inf_r' => '异常熟练',
                    'ex_inf_punish' => '同异常倍率',
                ]);
            case 'combat_weather':
                return self::matrixColumns('天气', 'label', [
                    'weather_attack_modifier' => '攻防%攻',
                    'weather_defend_modifier' => '防修正%',
                    'weather_find_r' => '发现率%',
                    'weather_hide_r' => '躲避率%',
                    'weather_active_r' => '先制率%',
                ]);
            case 'combat_pose':
                return self::matrixColumns('姿态', 'label', [
                    'pose_attack_modifier' => '攻击%',
                    'pose_defend_modifier' => '防御%',
                    'pose_find_modifier' => '遇敌%',
                    'pose_hide_modifier' => '躲避%',
                    'pose_active_modifier' => '先制%',
                    'pose_counter_modifier' => '反击%',
                ]);
            case 'combat_tactic':
                return self::matrixColumns('策略', 'label', [
                    'tactic_attack_modifier' => '攻击%',
                    'tactic_defend_modifier' => '防御%',
                    'tactic_hide_modifier' => '躲避%',
                    'tactic_active_modifier' => '先制%',
                    'tactic_counter_modifier' => '反击%',
                ]);
            case 'combat_pls':
                return self::matrixColumns('地点', 'label', [
                    'pls_attack_modifier' => '攻击%',
                    'pls_defend_modifier' => '防御%',
                    'pls_find_modifier' => '遇敌%',
                    'pls_hide_modifier' => '隐蔽%',
                ]);
            case 'spawn_rule_init':
                return [
                    ['key' => 'typeId', 'label' => 'NPC类别ID', 'type' => 'int', 'size' => 6],
                    ['key' => 'num', 'label' => '开局总数', 'type' => 'int', 'size' => 6],
                    ['key' => 'pls', 'label' => '落点 (99随机/null按sub/数组)', 'type' => 'mixedjson', 'size' => 22],
                    ['key' => 'exclude', 'label' => '排除NPC名(逗号分隔)', 'type' => 'list', 'size' => 28],
                ];
            case 'spawn_rule_add':
                return [
                    ['key' => 'typeId', 'label' => 'NPC类别ID', 'type' => 'int', 'size' => 6],
                    ['key' => 'num', 'label' => '默认召唤数', 'type' => 'int', 'size' => 6],
                    ['key' => 'pls', 'label' => '落点 (99随机/图ID/name:图名)', 'type' => 'mixedjson', 'size' => 26],
                ];
            case 'spawn_sub_pls':
                return [
                    ['key' => 'typeId', 'label' => 'NPC类别ID', 'type' => 'int', 'size' => 6],
                    ['key' => 'npc_name', 'label' => 'NPC名称', 'type' => 'string', 'size' => 22],
                    ['key' => 'pls_list', 'label' => '固定地图ID列表(逗号分隔)', 'type' => 'intlist', 'size' => 20],
                ];
            case 'npc_evolve_row':
                return [
                    ['key' => 'typeId', 'label' => 'NPC类别ID', 'type' => 'int', 'size' => 6],
                    ['key' => 'from_name', 'label' => '进化前名称', 'type' => 'string', 'size' => 24],
                    ['key' => 'to_name', 'label' => '进化后名称', 'type' => 'string', 'size' => 24],
                ];
            case 'npc_basic_row':
                return [
                    ['key' => 'typeId', 'label' => '类别', 'type' => 'int', 'size' => 4, 'readonly' => true],
                    ['key' => 'name', 'label' => 'NPC名称', 'type' => 'string', 'size' => 20, 'readonly' => true],
                    ['key' => 'source', 'label' => '来源', 'type' => 'string', 'size' => 5, 'readonly' => true],
                    ['key' => 'lvl', 'label' => '等级', 'type' => 'int', 'size' => 4],
                    ['key' => 'mhp', 'label' => '生命', 'type' => 'int', 'size' => 7],
                    ['key' => 'msp', 'label' => '体力', 'type' => 'int', 'size' => 6],
                    ['key' => 'att', 'label' => '攻击', 'type' => 'int', 'size' => 6],
                    ['key' => 'def', 'label' => '防御', 'type' => 'int', 'size' => 6],
                    ['key' => 'money', 'label' => '金钱', 'type' => 'int', 'size' => 7],
                    ['key' => 'club', 'label' => '社团', 'type' => 'int', 'size' => 4],
                    ['key' => 'wep', 'label' => '武器名', 'type' => 'string', 'size' => 20],
                    ['key' => 'wepe', 'label' => '武器效', 'type' => 'int', 'size' => 6],
                ];
            case 'item_tuple':
            default:
                return [
                    ['key' => 'itm', 'label' => '物品名', 'type' => 'string', 'size' => 24],
                    ['key' => 'itmk', 'label' => '类别', 'type' => 'string', 'size' => 6],
                    ['key' => 'itme', 'label' => '效果', 'type' => 'numstr', 'size' => 6, 'allowInf' => false],
                    ['key' => 'itms', 'label' => '耐久', 'type' => 'numstr', 'size' => 6, 'allowInf' => true],
                    ['key' => 'itmsk', 'label' => '属性', 'type' => 'string', 'size' => 10],
                ];
        }
    }

    /**
     * Describe top-level scalar fields editable per domain via the "全局参数" card.
     *
     * @return array<int, array<string, mixed>>
     */
    public static function domainScalarSpecs(string $domain): array
    {
        switch ($domain) {
            case 'audio':
                return [
                    ['key' => 'default_volume', 'label' => '默认音量 (%)', 'type' => 'int', 'size' => 6],
                    ['key' => 'regular_bgm', 'label' => '常规默认曲集 (逗号分隔)', 'type' => 'list', 'size' => 28],
                ];
            case 'club21':
                return [
                    ['key' => 'itms_extract_rate', 'label' => '耐久提取体力倍率', 'type' => 'int', 'size' => 6, 'path' => ['scalar_rates', 'itms_extract_rate']],
                    ['key' => 'itms_infinite_extract_rate', 'label' => '无限耐久提取固定消耗', 'type' => 'int', 'size' => 6, 'path' => ['scalar_rates', 'itms_infinite_extract_rate']],
                    ['key' => 'itme_extract_rate', 'label' => '效果提取体力倍率', 'type' => 'int', 'size' => 6, 'path' => ['scalar_rates', 'itme_extract_rate']],
                    ['key' => 'insert_rate', 'label' => '插入片段体力系数', 'type' => 'int', 'size' => 6, 'path' => ['scalar_rates', 'insert_rate']],
                    ['key' => 'merge_rate', 'label' => '合并片段系数', 'type' => 'int', 'size' => 6, 'path' => ['scalar_rates', 'merge_rate']],
                ];
            case 'elementmix':
                return [
                    ['key' => 'no_emix_circulation', 'label' => '合成灵魂绑定 (0/1)', 'type' => 'int', 'size' => 4],
                    ['key' => 'blacklotususe', 'label' => '黑莲消耗标记 (0/1)', 'type' => 'int', 'size' => 4],
                    ['key' => 'split_corpse_lvl_r', 'label' => '尸体拆解等级倍率', 'type' => 'float', 'size' => 6],
                    ['key' => 'split_default_itmk_r', 'label' => '默认类别拆解系数', 'type' => 'float', 'size' => 6],
                    ['key' => 'split_default_itmsk_fix', 'label' => '默认单属性元素价值', 'type' => 'int', 'size' => 6],
                ];
            case 'combatcfg':
                return [
                    ['key' => 'pose_attack_active', 'label' => '姿态攻击仅先制生效 (0/1)', 'type' => 'int', 'size' => 4],
                    ['key' => 'pose_defend_active', 'label' => '姿态防御仅受先制生效 (0/1)', 'type' => 'int', 'size' => 4],
                    ['key' => 'tactic_attack_active', 'label' => '策略攻击仅反击生效 (0/1)', 'type' => 'int', 'size' => 4],
                    ['key' => 'tactic_defend_active', 'label' => '策略防御仅受反击生效 (0/1)', 'type' => 'int', 'size' => 4],
                ];
            case 'spawn_rules':
                return [
                    ['key' => 'game_maps_mode', 'label' => '快速抽图配方 (JSON 或 null=全量35图)', 'type' => 'mixedjson', 'size' => 75],
                ];
            default:
                return [];
        }
    }

    /**
     * Resolve an editable section view `(schema, rows, allowAddDel, filterOptions, commit callback)`.
     *
     * @param array<string, mixed> $data
     * @return array<string, mixed>
     */
    public static function resolveSubpool(array &$data, string $domain, string $subpool): array
    {
        if ($domain === 'loot_pools') {
            if (strpos($subpool, 'flat:') === 0) {
                $pk = substr($subpool, 5);
                if (isset($data['flat_pools'][$pk]) && is_array($data['flat_pools'][$pk])) {
                    return self::makeDirectCtx('item_tuple', "flat_pools / {$pk}", $data['flat_pools'][$pk], '', true);
                }
            } elseif (strpos($subpool, 'tier:') === 0) {
                $parts = explode(':', $subpool, 3);
                if (count($parts) === 3) {
                    $pk = $parts[1];
                    $tk = $parts[2];
                    if (isset($data['tiered_pools'][$pk]['tiers'][$tk]) && is_array($data['tiered_pools'][$pk]['tiers'][$tk])) {
                        return self::makeDirectCtx('item_tuple', "tiered_pools / {$pk} / {$tk}", $data['tiered_pools'][$pk]['tiers'][$tk], $pk, true);
                    }
                }
            }
        } elseif ($domain === 'shop_catalog' && isset($data['items']) && is_array($data['items'])) {
            return self::makeDirectCtx('shop_item', 'shop_catalog / items', $data['items'], '', true, 'kind', '商店类目');
        } elseif ($domain === 'special_craft' && in_array($subpool, ['synitem', 'overlay', 'wepchange'], true) && isset($data[$subpool]) && is_array($data[$subpool])) {
            return self::makeDirectCtx($subpool, "special_craft / {$subpool}", $data[$subpool], '', true);
        } elseif ($domain === 'mixitem' && isset($data['recipes']) && is_array($data['recipes'])) {
            return self::makeDirectCtx('mixrecipe', 'mixitem / recipes', $data['recipes'], '', true, 'class', '合成类别');
        } elseif ($domain === 'setitems') {
            return self::resolveSetItems($data, $subpool);
        } elseif ($domain === 'audio') {
            return self::resolveAudio($data, $subpool);
        } elseif ($domain === 'club21') {
            return self::resolveClub21($data, $subpool);
        } elseif ($domain === 'elementmix') {
            return self::resolveElementMix($data, $subpool);
        } elseif ($domain === 'combatcfg') {
            return self::resolveCombatCfg($data, $subpool);
        } elseif ($domain === 'spawn_rules') {
            return self::resolveSpawnRules($data, $subpool);
        } elseif ($domain === 'npc_dict') {
            return self::resolveNpcDict($data, $subpool);
        }

        $empty = [];
        return ['valid' => false, 'schema' => '', 'title' => '', 'rows' => $empty, 'tiered_key' => '', 'direct' => false, 'allow_add' => false];
    }

    /**
     * Commit edited virtual/direct rows back into the target domain JSON structure.
     *
     * @param array<string, mixed> $data
     * @param array<int, array<string, mixed>> $newRows
     */
    public static function commitSubpoolRows(array &$data, string $domain, string $subpool, array $newRows): void
    {
        if ($domain === 'loot_pools') {
            if (strpos($subpool, 'flat:') === 0) {
                $pk = substr($subpool, 5);
                $data['flat_pools'][$pk] = $newRows;
            } elseif (strpos($subpool, 'tier:') === 0) {
                $parts = explode(':', $subpool, 3);
                if (count($parts) === 3) {
                    $data['tiered_pools'][$parts[1]]['tiers'][$parts[2]] = $newRows;
                }
            }
            return;
        }
        if ($domain === 'shop_catalog') {
            $data['items'] = $newRows;
            return;
        }
        if ($domain === 'special_craft' && in_array($subpool, ['synitem', 'overlay', 'wepchange'], true)) {
            $data[$subpool] = $newRows;
            return;
        }
        if ($domain === 'mixitem') {
            $data['recipes'] = $newRows;
            return;
        }
        if ($domain === 'setitems') {
            self::commitSetItems($data, $subpool, $newRows);
            return;
        }
        if ($domain === 'audio') {
            self::commitAudio($data, $subpool, $newRows);
            return;
        }
        if ($domain === 'club21') {
            self::commitClub21($data, $subpool, $newRows);
            return;
        }
        if ($domain === 'elementmix') {
            self::commitElementMix($data, $subpool, $newRows);
            return;
        }
        if ($domain === 'combatcfg') {
            self::commitCombatCfg($data, $subpool, $newRows);
            return;
        }
        if ($domain === 'spawn_rules') {
            self::commitSpawnRules($data, $subpool, $newRows);
            return;
        }
        if ($domain === 'npc_dict') {
            self::commitNpcDict($data, $subpool, $newRows);
        }
    }

    /**
     * Normalize scalar/numeric inputs consistently with ConfigRepository rules.
     *
     * @param mixed $raw
     * @return mixed
     */
    public static function normalizeScalar($raw, string $type, bool $allowInf = false)
    {
        $s = trim((string)$raw);
        if ($type === 'int') {
            return intval($s);
        }
        if ($type === 'optint') {
            return $s === '' ? null : intval($s);
        }
        if ($type === 'float') {
            if ($s === '') {
                return 0;
            }
            return preg_match('/^-?\d+$/', $s) ? intval($s) : floatval($s);
        }
        if ($type === 'numstr') {
            if ($allowInf && ($s === '∞' || $s === 'INF')) {
                return $s;
            }
            if ($s === '') {
                return 0;
            }
            if (preg_match('/^-?\d+$/', $s)) {
                return intval($s);
            }
            return $s;
        }
        if ($type === 'optstr') {
            return $s === '' ? null : $s;
        }
        if ($type === 'mixedjson') {
            if (strtolower($s) === 'null') {
                return null;
            }
            if ($s !== '' && ($s[0] === '{' || $s[0] === '[')) {
                $decoded = json_decode($s, true);
                if (is_array($decoded)) {
                    return $decoded;
                }
            }
            if (preg_match('/^-?\d+$/', $s)) {
                return intval($s);
            }
            return $s;
        }
        return $s;
    }

    /** @return array<string, string> */
    public static function flattenRow(string $schemaName, array $row): array
    {
        $cols = self::schemaColumns($schemaName);
        $flat = [];
        foreach ($cols as $c) {
            $k = $c['key'];
            $src = (!empty($c['group']) && isset($row[$c['group']]) && is_array($row[$c['group']])) ? $row[$c['group']] : $row;
            $val = array_key_exists($k, $src) ? $src[$k] : '';
            if ($c['type'] === 'list' || $c['type'] === 'intlist') {
                $flat[$k] = is_array($val) ? implode(',', $val) : (string)$val;
            } elseif ($c['type'] === 'mixedjson') {
                if ($val === null) {
                    $flat[$k] = 'null';
                } elseif (is_array($val)) {
                    $flat[$k] = (string)json_encode($val, JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES);
                } else {
                    $flat[$k] = (string)$val;
                }
            } else {
                $flat[$k] = $val === null ? '' : (string)$val;
            }
        }
        return $flat;
    }

    /**
     * Rebuild structured row from flattened string fields.
     *
     * @param array<string, string> $flat
     * @param array<string, mixed>|null $origRow
     * @return array<string, mixed>
     */
    public static function buildStructuredRow(string $schemaName, array $flat, ?array $origRow = null): array
    {
        $cols = self::schemaColumns($schemaName);
        $out = [];
        $hasResult = false;
        foreach ($cols as $c) {
            if (!empty($c['group']) && $c['group'] === 'result') {
                $hasResult = true;
                break;
            }
        }
        if ($hasResult) {
            $out['result'] = [];
        }

        foreach ($cols as $c) {
            $k = $c['key'];
            if (!empty($c['readonly']) && is_array($origRow) && array_key_exists($k, $origRow)) {
                $out[$k] = $origRow[$k];
                continue;
            }
            $raw = isset($flat[$k]) ? $flat[$k] : '';
            if ($c['type'] === 'list') {
                $arr = [];
                foreach (explode(',', (string)$raw) as $part) {
                    $part = trim($part);
                    if ($part !== '') {
                        $arr[] = $part;
                    }
                }
                $parsed = $arr;
            } elseif ($c['type'] === 'intlist') {
                $arr = [];
                foreach (explode(',', (string)$raw) as $part) {
                    $part = trim($part);
                    if ($part !== '') {
                        $arr[] = intval($part);
                    }
                }
                $parsed = $arr;
            } else {
                $parsed = self::normalizeScalar($raw, $c['type'], !empty($c['allowInf']));
            }

            if ($c['type'] === 'optstr' && $parsed === null) {
                continue;
            }
            if ($c['type'] === 'optint' && $parsed === null) {
                continue;
            }
            if (!empty($c['group'])) {
                $out[$c['group']][$k] = $parsed;
            } else {
                $out[$k] = $parsed;
            }
        }
        return $out;
    }

    public static function isRowEmpty(string $schemaName, array $row): bool
    {
        switch ($schemaName) {
            case 'wepchange':
                return trim((string)($row['from'] ?? '')) === '' && trim((string)($row['to'] ?? '')) === '';
            case 'synitem':
            case 'overlay':
            case 'mixrecipe':
                $res = isset($row['result']) && is_array($row['result']) ? $row['result'] : [];
                return trim((string)($res['itm'] ?? '')) === '' && trim((string)($res['itmk'] ?? '')) === '';
            case 'emix_fix':
                return trim((string)($row['itm'] ?? '')) === '' && trim((string)($row['stuff_pairs'] ?? '')) === '';
            case 'emix_combo':
                return trim((string)($row['result'] ?? '')) === '' && empty($row['stuff']);
            case 'set_info':
                return trim((string)($row['id'] ?? '')) === '';
            case 'set_part':
                return trim((string)($row['itm'] ?? '')) === '' || trim((string)($row['slot'] ?? '')) === '';
            case 'bgm_track':
                return trim((string)($row['name'] ?? '')) === '' && trim((string)($row['url'] ?? '')) === '';
            case 'bgm_book':
            case 'key_strlist':
            case 'kv_int':
            case 'kv_float':
            case 'kv_mixed':
                return trim((string)($row['key'] ?? '')) === '';
            case 'emix_slip_row':
                return trim((string)($row['val'] ?? '')) === '';
            case 'club21_frag':
                return trim((string)($row['fragment'] ?? '')) === '';
            case 'spawn_rule_init':
            case 'spawn_rule_add':
                return intval($row['typeId'] ?? 0) <= 0;
            case 'spawn_sub_pls':
                return intval($row['typeId'] ?? 0) <= 0 || trim((string)($row['npc_name'] ?? '')) === '';
            case 'npc_evolve_row':
                return intval($row['typeId'] ?? 0) <= 0 || trim((string)($row['from_name'] ?? '')) === '';
            case 'npc_basic_row':
                return trim((string)($row['name'] ?? '')) === '';
            default:
                return trim((string)($row['itm'] ?? '')) === '' && trim((string)($row['itmk'] ?? '')) === '';
        }
    }

    /** @return array<string, mixed> */
    private static function makeDirectCtx(
        string $schema,
        string $title,
        array $rows,
        string $tieredKey = '',
        bool $allowAdd = true,
        string $filterField = '',
        string $filterLabel = ''
    ): array {
        return [
            'valid' => true,
            'schema' => $schema,
            'title' => $title,
            'rows' => $rows,
            'tiered_key' => $tieredKey,
            'allow_add' => $allowAdd,
            'filter_field' => $filterField,
            'filter_label' => $filterLabel,
        ];
    }

    /** @return array<int, array<string, mixed>> */
    private static function matrixColumns(string $keyLabel, string $keyCol, array $mapCols): array
    {
        $cols = [['key' => 'key', 'label' => $keyLabel, 'type' => 'string', 'size' => 5, 'readonly' => true]];
        if ($keyCol === 'label') {
            $cols[] = ['key' => 'label', 'label' => '名称', 'type' => 'string', 'size' => 14, 'readonly' => true];
        }
        foreach ($mapCols as $k => $lbl) {
            $isStr = ($k === 'def_kind');
            $isFloat = in_array($k, ['hitrate_r', 'skill_dmg', 'ex_skill_inf_r', 'ex_inf_punish'], true);
            $cols[] = [
                'key' => $k,
                'label' => $lbl,
                'type' => $isStr ? 'string' : ($isFloat ? 'float' : 'optint'),
                'size' => $isStr ? 4 : ($isFloat ? 6 : 5),
            ];
        }
        return $cols;
    }

    // ── Domain Adapters ──

    private static function resolveSetItems(array $data, string $subpool): array
    {
        if ($subpool === 'sets' && isset($data['set_items_info']) && is_array($data['set_items_info'])) {
            $rows = [];
            foreach ($data['set_items_info'] as $sid => $info) {
                $act = isset($info['active']) && is_array($info['active']) ? $info['active'] : [1, 1];
                $rows[] = [
                    'id' => (string)$sid,
                    'name' => (string)($info['name'] ?? ''),
                    'active_min' => (int)($act[0] ?? 1),
                    'active_max' => (int)($act[1] ?? 1),
                ];
            }
            return self::makeDirectCtx('set_info', 'setitems / set_items_info', $rows, '', true);
        }
        if ($subpool === 'parts' && isset($data['set_items']) && is_array($data['set_items'])) {
            $rows = [];
            foreach ($data['set_items'] as $slot => $items) {
                if (!is_array($items)) {
                    continue;
                }
                foreach ($items as $itm => $sid) {
                    $rows[] = ['slot' => (string)$slot, 'itm' => (string)$itm, 'set_id' => (string)$sid];
                }
            }
            return self::makeDirectCtx('set_part', 'setitems / set_items', $rows, '', true, 'slot', '装备部位');
        }
        $empty = [];
        return ['valid' => false, 'rows' => $empty];
    }

    private static function commitSetItems(array &$data, string $subpool, array $rows): void
    {
        if ($subpool === 'sets') {
            $out = [];
            foreach ($rows as $r) {
                $id = trim((string)($r['id'] ?? ''));
                if ($id === '') {
                    continue;
                }
                $out[$id] = [
                    'name' => (string)($r['name'] ?? ''),
                    'active' => [(int)($r['active_min'] ?? 1), (int)($r['active_max'] ?? 1)],
                ];
            }
            $data['set_items_info'] = $out;
        } elseif ($subpool === 'parts') {
            $out = ['wep' => [], 'arb' => [], 'arh' => [], 'ara' => [], 'arf' => [], 'art' => []];
            foreach ($rows as $r) {
                $slot = trim((string)($r['slot'] ?? ''));
                $itm = trim((string)($r['itm'] ?? ''));
                $sid = trim((string)($r['set_id'] ?? ''));
                if ($slot === '' || $itm === '') {
                    continue;
                }
                if (!isset($out[$slot])) {
                    $out[$slot] = [];
                }
                $out[$slot][$itm] = $sid;
            }
            $data['set_items'] = $out;
        }
    }

    private static function resolveAudio(array $data, string $subpool): array
    {
        if ($subpool === 'bgmlist' && isset($data['bgmlist']) && is_array($data['bgmlist'])) {
            $rows = [];
            foreach ($data['bgmlist'] as $id => $track) {
                $rows[] = [
                    'id' => (int)$id,
                    'name' => (string)($track['name'] ?? ''),
                    'url' => (string)($track['url'] ?? ''),
                    'type' => (string)($track['type'] ?? 'audio/mpeg'),
                ];
            }
            return self::makeDirectCtx('bgm_track', 'audio / bgmlist', $rows, '', true);
        }
        if ($subpool === 'bgmbook' && isset($data['bgmbook']) && is_array($data['bgmbook'])) {
            $rows = [];
            foreach ($data['bgmbook'] as $book => $tracks) {
                $rows[] = ['key' => (string)$book, 'tracks' => is_array($tracks) ? $tracks : []];
            }
            return self::makeDirectCtx('bgm_book', 'audio / bgmbook', $rows, '', true);
        }
        if (($subpool === 'pls_bgm' || $subpool === 'event_bgm') && isset($data[$subpool]) && is_array($data[$subpool])) {
            $rows = [];
            foreach ($data[$subpool] as $k => $books) {
                $rows[] = ['key' => (string)$k, 'books' => is_array($books) ? $books : []];
            }
            return self::makeDirectCtx('key_strlist', "audio / {$subpool}", $rows, '', true);
        }
        return ['valid' => false, 'rows' => []];
    }

    private static function commitAudio(array &$data, string $subpool, array $rows): void
    {
        if ($subpool === 'bgmlist') {
            $out = [];
            foreach ($rows as $r) {
                $id = (int)($r['id'] ?? 0);
                $out[$id] = [
                    'name' => (string)($r['name'] ?? ''),
                    'url' => (string)($r['url'] ?? ''),
                    'type' => (string)($r['type'] ?? 'audio/mpeg'),
                ];
            }
            ksort($out, SORT_NUMERIC);
            $data['bgmlist'] = $out;
        } elseif ($subpool === 'bgmbook') {
            $out = [];
            foreach ($rows as $r) {
                $k = trim((string)($r['key'] ?? ''));
                if ($k !== '') {
                    $out[$k] = isset($r['tracks']) && is_array($r['tracks']) ? $r['tracks'] : [];
                }
            }
            $data['bgmbook'] = $out;
        } elseif ($subpool === 'pls_bgm' || $subpool === 'event_bgm') {
            $out = [];
            foreach ($rows as $r) {
                $kStr = trim((string)($r['key'] ?? ''));
                if ($kStr === '') {
                    continue;
                }
                $k = ($subpool === 'pls_bgm' && preg_match('/^\d+$/', $kStr)) ? intval($kStr) : $kStr;
                $out[$k] = isset($r['books']) && is_array($r['books']) ? $r['books'] : [];
            }
            $data[$subpool] = $out;
        }
    }

    private static function resolveClub21(array $data, string $subpool): array
    {
        if ($subpool === 'itmsk_extract_rate' && isset($data['itmsk_extract_rate']) && is_array($data['itmsk_extract_rate'])) {
            $rows = [];
            foreach ($data['itmsk_extract_rate'] as $k => $v) {
                $rows[] = ['key' => (string)$k, 'val' => (int)$v];
            }
            return self::makeDirectCtx('kv_int', 'club21 / itmsk_extract_rate', $rows, '', true);
        }
        if ($subpool === 'fragments' && isset($data['item_name_fragment_list']) && is_array($data['item_name_fragment_list'])) {
            $rows = [];
            foreach ($data['item_name_fragment_list'] as $tier => $frags) {
                if (!is_array($frags)) {
                    continue;
                }
                foreach ($frags as $frag) {
                    $rows[] = ['tier' => (int)$tier, 'fragment' => (string)$frag];
                }
            }
            return self::makeDirectCtx('club21_frag', 'club21 / item_name_fragment_list', $rows, '', true, 'tier', '字段等级');
        }
        if ($subpool === 'tier_rates' && isset($data['name_fragment_rate']) && is_array($data['name_fragment_rate'])) {
            $rows = [];
            foreach ($data['name_fragment_rate'] as $tier => $rate) {
                $rows[] = [
                    'tier' => (int)$tier,
                    'rate' => $rate,
                    'avail_num' => (int)($data['name_fragment_available_num'][$tier] ?? 0),
                ];
            }
            return self::makeDirectCtx('club21_tier_rate', 'club21 / fragment_rates', $rows, '', false);
        }
        return ['valid' => false, 'rows' => []];
    }

    private static function commitClub21(array &$data, string $subpool, array $rows): void
    {
        if ($subpool === 'itmsk_extract_rate') {
            $out = [];
            foreach ($rows as $r) {
                $k = trim((string)($r['key'] ?? ''));
                if ($k !== '') {
                    $out[$k] = (int)($r['val'] ?? 0);
                }
            }
            $data['itmsk_extract_rate'] = $out;
        } elseif ($subpool === 'fragments') {
            $out = [0 => [], 1 => [], 2 => [], 3 => []];
            foreach ($rows as $r) {
                $t = max(0, min(3, (int)($r['tier'] ?? 0)));
                $f = trim((string)($r['fragment'] ?? ''));
                if ($f !== '') {
                    $out[$t][] = $f;
                }
            }
            $data['item_name_fragment_list'] = $out;
        } elseif ($subpool === 'tier_rates') {
            $rates = [];
            $nums = [];
            foreach ($rows as $r) {
                $t = (int)($r['tier'] ?? 0);
                $rates[$t] = $r['rate'] ?? 1.0;
                $nums[$t] = (int)($r['avail_num'] ?? 0);
            }
            $data['name_fragment_rate'] = $rates;
            $data['name_fragment_available_num'] = $nums;
        }
    }

    private static function resolveElementMix(array $data, string $subpool): array
    {
        if ($subpool === 'emix_fixlist' && isset($data['emix_fixlist']) && is_array($data['emix_fixlist'])) {
            $rows = [];
            foreach ($data['emix_fixlist'] as $e) {
                $pairs = [];
                foreach (($e['stuff'] ?? []) as $p) {
                    $pairs[] = ((int)($p[0] ?? 0)) . ':' . ((int)($p[1] ?? 0));
                }
                $res = $e['result'] ?? [];
                $rows[] = [
                    'stuff_pairs' => implode(',', $pairs),
                    'itm' => (string)($res[0] ?? ''),
                    'itmk' => (string)($res[1] ?? ''),
                    'itme' => $res[2] ?? 0,
                    'itms' => $res[3] ?? 0,
                    'itmsk' => (string)($res[4] ?? ''),
                ];
            }
            return self::makeDirectCtx('emix_fix', 'elementmix / emix_fixlist', $rows, '', true);
        }
        if (($subpool === 'dommix_list' || $subpool === 'submix_list') && isset($data[$subpool]) && is_array($data[$subpool])) {
            return self::makeDirectCtx('emix_combo', "elementmix / {$subpool}", $data[$subpool], '', true);
        }
        if ($subpool === 'split_itmk_r' && isset($data['split_itmk_r']) && is_array($data['split_itmk_r'])) {
            $rows = [];
            foreach ($data['split_itmk_r'] as $k => $v) {
                $rows[] = ['key' => (string)$k, 'val' => $v];
            }
            return self::makeDirectCtx('kv_float', 'elementmix / split_itmk_r', $rows, '', true);
        }
        if (($subpool === 'split_itmsk_fix' || $subpool === 'split_itm_fix') && isset($data[$subpool]) && is_array($data[$subpool])) {
            $rows = [];
            foreach ($data[$subpool] as $k => $v) {
                $rows[] = ['key' => (string)$k, 'val' => $v];
            }
            return self::makeDirectCtx('kv_mixed', "elementmix / {$subpool}", $rows, '', true);
        }
        if ($subpool === 'emix_slip' && isset($data['emix_slip']) && is_array($data['emix_slip'])) {
            $rows = [];
            foreach ($data['emix_slip'] as $k => $v) {
                $rows[] = ['key' => (int)$k, 'val' => (string)$v];
            }
            return self::makeDirectCtx('emix_slip_row', 'elementmix / emix_slip', $rows, '', true);
        }
        return ['valid' => false, 'rows' => []];
    }

    private static function commitElementMix(array &$data, string $subpool, array $rows): void
    {
        if ($subpool === 'emix_fixlist') {
            $out = [];
            foreach ($rows as $r) {
                $stuff = [];
                foreach (explode(',', (string)($r['stuff_pairs'] ?? '')) as $p) {
                    $p = trim($p);
                    if (preg_match('/^(\d+):(\d+)$/', $p, $m)) {
                        $stuff[] = [intval($m[1]), intval($m[2])];
                    }
                }
                if (empty($stuff) && trim((string)($r['itm'] ?? '')) === '') {
                    continue;
                }
                $out[] = [
                    'stuff' => $stuff,
                    'result' => [
                        (string)($r['itm'] ?? ''),
                        (string)($r['itmk'] ?? ''),
                        $r['itme'] ?? 0,
                        $r['itms'] ?? 0,
                        (string)($r['itmsk'] ?? ''),
                    ],
                ];
            }
            $data['emix_fixlist'] = $out;
        } elseif ($subpool === 'dommix_list' || $subpool === 'submix_list') {
            $data[$subpool] = $rows;
        } elseif ($subpool === 'split_itmk_r') {
            $out = [];
            foreach ($rows as $r) {
                $k = trim((string)($r['key'] ?? ''));
                if ($k !== '') {
                    $out[$k] = $r['val'] ?? 0;
                }
            }
            $data['split_itmk_r'] = $out;
        } elseif ($subpool === 'split_itmsk_fix' || $subpool === 'split_itm_fix') {
            $out = [];
            foreach ($rows as $r) {
                $k = trim((string)($r['key'] ?? ''));
                if ($k !== '') {
                    $out[$k] = $r['val'] ?? '';
                }
            }
            $data[$subpool] = $out;
        } elseif ($subpool === 'emix_slip') {
            $out = [];
            foreach ($rows as $r) {
                $out[(int)($r['key'] ?? count($out))] = (string)($r['val'] ?? '');
            }
            ksort($out, SORT_NUMERIC);
            $data['emix_slip'] = array_values($out);
        }
    }

    /** @return array<string, mixed> */
    private static function matrixSpec(string $subpool): ?array
    {
        switch ($subpool) {
            case 'wep_rates':
                return [
                    'schema' => 'combat_wep',
                    'keys' => ['N', 'P', 'K', 'G', 'C', 'D', 'F', 'J', 'B'],
                    'maps' => ['counter_obbs', 'rangeinfo', 'hitrate_obbs', 'hitrate_max_obbs', 'hitrate_r', 'dmg_fluc', 'skill_dmg', 'infobbs', 'wepimprate', 'def_kind'],
                ];
            case 'ex_rates':
                return [
                    'schema' => 'combat_ex',
                    'keys' => ['p', 'u', 'i', 'd', 'e', 'w', 'f', 'k'],
                    'maps' => ['ex_base_dmg', 'ex_max_dmg', 'ex_wep_dmg', 'ex_skill_dmg', 'ex_dmg_fluc', 'ex_inf_r', 'ex_max_inf_r', 'ex_skill_inf_r', 'ex_inf_punish'],
                ];
            case 'weather_mod':
                return [
                    'schema' => 'combat_weather',
                    'keys' => range(0, 18),
                    'labels' => $GLOBALS['wthinfo'] ?? [],
                    'maps' => ['weather_attack_modifier', 'weather_defend_modifier', 'weather_find_r', 'weather_hide_r', 'weather_active_r'],
                ];
            case 'pose_mod':
                return [
                    'schema' => 'combat_pose',
                    'keys' => range(0, 7),
                    'labels' => $GLOBALS['poseinfo'] ?? [0 => '通常', 1 => '作战', 2 => '强袭', 3 => '探物', 4 => '偷袭', 5 => '治疗', 6 => '狂飙', 7 => '哨戒'],
                    'maps' => ['pose_attack_modifier', 'pose_defend_modifier', 'pose_find_modifier', 'pose_hide_modifier', 'pose_active_modifier', 'pose_counter_modifier'],
                ];
            case 'tactic_mod':
                return [
                    'schema' => 'combat_tactic',
                    'keys' => range(0, 4),
                    'labels' => $GLOBALS['tacinfo'] ?? [0 => '通常', 1 => '-', 2 => '重视防御', 3 => '重视反击', 4 => '重视躲避'],
                    'maps' => ['tactic_attack_modifier', 'tactic_defend_modifier', 'tactic_hide_modifier', 'tactic_active_modifier', 'tactic_counter_modifier'],
                ];
            case 'pls_mod':
                return [
                    'schema' => 'combat_pls',
                    'keys' => range(0, 34),
                    'labels' => $GLOBALS['plsinfo'] ?? [],
                    'maps' => ['pls_attack_modifier', 'pls_defend_modifier', 'pls_find_modifier', 'pls_hide_modifier'],
                ];
            default:
                return null;
        }
    }

    private static function resolveCombatCfg(array $data, string $subpool): array
    {
        $spec = self::matrixSpec($subpool);
        if ($spec === null) {
            return ['valid' => false, 'rows' => []];
        }
        $rows = [];
        $labels = $spec['labels'] ?? [];
        foreach ($spec['keys'] as $k) {
            $row = ['key' => (string)$k];
            if (!empty($labels)) {
                $row['label'] = strip_tags((string)($labels[$k] ?? "#{$k}"));
            }
            foreach ($spec['maps'] as $m) {
                if (isset($data[$m]) && is_array($data[$m]) && array_key_exists($k, $data[$m])) {
                    $row[$m] = $data[$m][$k];
                }
            }
            $rows[] = $row;
        }
        return self::makeDirectCtx($spec['schema'], "combatcfg / {$subpool}", $rows, '', false);
    }

    private static function commitCombatCfg(array &$data, string $subpool, array $rows): void
    {
        $spec = self::matrixSpec($subpool);
        if ($spec === null) {
            return;
        }
        foreach ($rows as $rowIdx => $r) {
            $origKey = $spec['keys'][$rowIdx] ?? ($r['key'] ?? null);
            if ($origKey === null) {
                continue;
            }
            foreach ($spec['maps'] as $m) {
                if (!isset($data[$m]) || !is_array($data[$m])) {
                    continue;
                }
                if (!array_key_exists($m, $r) || $r[$m] === null) {
                    if (array_key_exists($origKey, $data[$m])) {
                        // Do not drop required numeric matrix cell when input is blank -> treat blank as unchanged or 0
                        $data[$m][$origKey] = $data[$m][$origKey];
                    }
                    continue;
                }
                $data[$m][$origKey] = $r[$m];
            }
        }
    }

    private static function resolveSpawnRules(array $data, string $subpool): array
    {
        if ($subpool === 'init' && isset($data['npc_spawn_config']['init']) && is_array($data['npc_spawn_config']['init'])) {
            $rows = [];
            foreach ($data['npc_spawn_config']['init'] as $tid => $cfg) {
                if (!is_array($cfg)) {
                    continue;
                }
                $rows[] = [
                    'typeId' => (int)$tid,
                    'num' => (int)($cfg['num'] ?? 0),
                    'pls' => array_key_exists('pls', $cfg) ? $cfg['pls'] : 99,
                    'exclude' => isset($cfg['exclude']) && is_array($cfg['exclude']) ? array_values($cfg['exclude']) : [],
                ];
            }
            return self::makeDirectCtx('spawn_rule_init', 'spawn_rules / init', $rows, '', true);
        }
        if ($subpool === 'add' && isset($data['npc_spawn_config']['add']) && is_array($data['npc_spawn_config']['add'])) {
            $rows = [];
            foreach ($data['npc_spawn_config']['add'] as $tid => $cfg) {
                if (!is_array($cfg)) {
                    continue;
                }
                $rows[] = [
                    'typeId' => (int)$tid,
                    'num' => (int)($cfg['num'] ?? 0),
                    'pls' => array_key_exists('pls', $cfg) ? $cfg['pls'] : 99,
                ];
            }
            return self::makeDirectCtx('spawn_rule_add', 'spawn_rules / add', $rows, '', true);
        }
        if ($subpool === 'sub_pls' && isset($data['npc_sub_pls']) && is_array($data['npc_sub_pls'])) {
            $rows = [];
            foreach ($data['npc_sub_pls'] as $tid => $subs) {
                if (!is_array($subs)) {
                    continue;
                }
                foreach ($subs as $npcName => $plsList) {
                    $rows[] = [
                        'typeId' => (int)$tid,
                        'npc_name' => (string)$npcName,
                        'pls_list' => is_array($plsList) ? array_values($plsList) : [],
                    ];
                }
            }
            return self::makeDirectCtx('spawn_sub_pls', 'spawn_rules / sub_pls', $rows, '', true);
        }
        return ['valid' => false, 'rows' => []];
    }

    private static function commitSpawnRules(array &$data, string $subpool, array $rows): void
    {
        if (!isset($data['npc_spawn_config']) || !is_array($data['npc_spawn_config'])) {
            $data['npc_spawn_config'] = ['init' => [], 'add' => []];
        }
        if ($subpool === 'init') {
            $out = [];
            foreach ($rows as $r) {
                $tid = intval($r['typeId'] ?? 0);
                if ($tid <= 0) {
                    continue;
                }
                $entry = [
                    'num' => intval($r['num'] ?? 0),
                    'pls' => array_key_exists('pls', $r) ? $r['pls'] : 99,
                ];
                if (!empty($r['exclude']) && is_array($r['exclude'])) {
                    $entry['exclude'] = array_values($r['exclude']);
                }
                $out[$tid] = $entry;
            }
            $data['npc_spawn_config']['init'] = $out;
        } elseif ($subpool === 'add') {
            $out = [];
            foreach ($rows as $r) {
                $tid = intval($r['typeId'] ?? 0);
                if ($tid <= 0) {
                    continue;
                }
                $out[$tid] = [
                    'num' => intval($r['num'] ?? 0),
                    'pls' => array_key_exists('pls', $r) ? $r['pls'] : 99,
                ];
            }
            $data['npc_spawn_config']['add'] = $out;
        } elseif ($subpool === 'sub_pls') {
            $out = [];
            foreach ($rows as $r) {
                $tid = intval($r['typeId'] ?? 0);
                $name = trim((string)($r['npc_name'] ?? ''));
                if ($tid <= 0 || $name === '') {
                    continue;
                }
                $out[$tid][$name] = isset($r['pls_list']) && is_array($r['pls_list'])
                    ? array_values(array_map('intval', $r['pls_list']))
                    : [];
            }
            $data['npc_sub_pls'] = $out;
        }
    }

    private static function resolveNpcDict(array $data, string $subpool): array
    {
        if ($subpool === 'evolve' && isset($data['npc_evolve']) && is_array($data['npc_evolve'])) {
            $rows = [];
            foreach ($data['npc_evolve'] as $tid => $pairs) {
                if (!is_array($pairs)) {
                    continue;
                }
                foreach ($pairs as $from => $to) {
                    $rows[] = [
                        'typeId' => (int)$tid,
                        'from_name' => (string)$from,
                        'to_name' => (string)$to,
                    ];
                }
            }
            return self::makeDirectCtx('npc_evolve_row', 'npc_dict / npc_evolve', $rows, '', true);
        }
        if ($subpool === 'templates' && isset($data['npcdict']) && is_array($data['npcdict'])) {
            $rows = [];
            foreach ($data['npcdict'] as $tid => $group) {
                if (!is_array($group)) {
                    continue;
                }
                foreach ($group as $name => $tpl) {
                    if (!is_array($tpl)) {
                        continue;
                    }
                    $rows[] = [
                        'typeId' => (int)$tid,
                        'name' => (string)$name,
                        'source' => (string)($tpl['source'] ?? 'sub'),
                        'lvl' => (int)($tpl['lvl'] ?? 0),
                        'mhp' => (int)($tpl['mhp'] ?? 0),
                        'msp' => (int)($tpl['msp'] ?? 0),
                        'att' => (int)($tpl['att'] ?? 0),
                        'def' => (int)($tpl['def'] ?? 0),
                        'money' => (int)($tpl['money'] ?? 0),
                        'club' => (int)($tpl['club'] ?? 0),
                        'wep' => (string)($tpl['wep'] ?? ''),
                        'wepe' => (int)($tpl['wepe'] ?? 0),
                    ];
                }
            }
            return self::makeDirectCtx('npc_basic_row', 'npc_dict / templates (核心基础字段)', $rows, '', false, 'typeId', 'NPC类别');
        }
        return ['valid' => false, 'rows' => []];
    }

    private static function commitNpcDict(array &$data, string $subpool, array $rows): void
    {
        if ($subpool === 'evolve') {
            $out = [];
            foreach ($rows as $r) {
                $tid = intval($r['typeId'] ?? 0);
                $from = trim((string)($r['from_name'] ?? ''));
                $to = trim((string)($r['to_name'] ?? ''));
                if ($tid <= 0 || $from === '' || $to === '') {
                    continue;
                }
                $out[$tid][$from] = $to;
            }
            $data['npc_evolve'] = $out;
        } elseif ($subpool === 'templates' && isset($data['npcdict']) && is_array($data['npcdict'])) {
            $editableCols = ['lvl', 'mhp', 'msp', 'att', 'def', 'money', 'club', 'wep', 'wepe'];
            foreach ($rows as $r) {
                $tid = $r['typeId'] ?? null;
                $name = isset($r['name']) ? (string)$r['name'] : '';
                if ($tid === null || $name === '' || !isset($data['npcdict'][$tid][$name])) {
                    continue;
                }
                foreach ($editableCols as $col) {
                    if (array_key_exists($col, $r)) {
                        $orig = $data['npcdict'][$tid][$name][$col] ?? null;
                        if (is_int($orig)) {
                            $data['npcdict'][$tid][$name][$col] = intval($r[$col]);
                        } else {
                            $data['npcdict'][$tid][$name][$col] = (string)$r[$col];
                        }
                    }
                }
            }
        }
    }
}
