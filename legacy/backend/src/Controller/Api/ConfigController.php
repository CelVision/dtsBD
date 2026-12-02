<?php

declare(strict_types=1);

namespace NMForce\PHPDTS\Controller\Api;

use Psr\Http\Message\ResponseFactoryInterface;
use Psr\Http\Message\ResponseInterface;
use Psr\Http\Message\ServerRequestInterface;
use Yiisoft\DataResponse\DataResponseFactoryInterface;
use Yiisoft\Http\Status;
use Yiisoft\Router\CurrentRoute;

/**
 * Serves normalized read-only game configuration dictionaries (`gamedata/config/*.json` + split maps + system enums)
 * with strict domain allowlisting, strong ETags (`304 Not Modified`), and cache headers.
 */
final class ConfigController extends AbstractApiController
{
    /** @var array<int, string> */
    private const ALLOWED_DOMAINS = [
        'loot_pools',
        'shop_catalog',
        'special_craft',
        'mixitem',
        'setitems',
        'audio',
        'club21',
        'elementmix',
        'combatcfg',
        'npc_dict',
        'spawn_rules',
        'map_meta',
    ];

    private string $gameRoot;

    public function __construct(
        DataResponseFactoryInterface $responseFactory,
        private ResponseFactoryInterface $psrResponseFactory,
        ?string $gameRoot = null,
    ) {
        parent::__construct($responseFactory);
        $this->gameRoot = $gameRoot ?? dirname(__DIR__, 3);
    }

    public function index(): ResponseInterface
    {
        $domains = [];
        foreach (self::ALLOWED_DOMAINS as $domain) {
            $path1 = $this->gameRoot . '/gamedata/config/' . $domain . '_1.json';
            $path2 = $this->gameRoot . '/gamedata/config/' . $domain . '_2.json';
            $domains[$domain] = [
                'availableCfgs' => array_values(array_filter([
                    is_file($path1) ? 1 : null,
                    is_file($path2) ? 2 : null,
                ])),
                'url' => '/api/v2/config/' . $domain,
            ];
        }

        return $this->ok([
            'domains' => $domains,
            'specialEndpoints' => [
                'system' => '/api/v2/config/system',
                'mapsAll' => '/api/v2/config/maps',
                'maps' => '/api/v2/config/maps/{id}',
                'titles' => '/api/v2/config/titles',
                'clubskills' => '/api/v2/config/clubskills',
                'vnmix' => '/api/v2/config/vnmix',
                'npc_help' => '/api/v2/config/npc_help',
                'help_intro' => '/api/v2/config/help_intro',
            ],
        ]);
    }

    public function domain(ServerRequestInterface $request, CurrentRoute $currentRoute): ResponseInterface
    {
        $domain = (string)($currentRoute->getArgument('domain') ?? '');
        $cfg = $this->resolveCfgParam($request);

        if ($domain === 'system') {
            return $this->servePayload($request, $this->loadPublicSystemMeta($cfg));
        }
        if ($domain === 'titles') {
            return $this->servePayload($request, $this->loadTitlesMeta());
        }
        if ($domain === 'clubskills') {
            return $this->servePayload($request, $this->loadClubSkillsMeta($cfg));
        }
        if ($domain === 'vnmix') {
            return $this->servePayload($request, $this->loadVnMixMeta($cfg));
        }
        if ($domain === 'npc_help') {
            return $this->servePayload($request, $this->loadNpcHelpMeta($cfg));
        }
        if ($domain === 'help_intro') {
            return $this->servePayload($request, $this->loadHelpIntroMeta($cfg));
        }

        if (!in_array($domain, self::ALLOWED_DOMAINS, true)) {
            return $this->error('config_domain_not_found', 'Unknown config domain requested.', Status::NOT_FOUND);
        }

        $targetPath = $this->gameRoot . "/gamedata/config/{$domain}_{$cfg}.json";
        if (!is_file($targetPath)) {
            $targetPath = $this->gameRoot . "/gamedata/config/{$domain}_1.json";
        }
        if (!is_file($targetPath)) {
            return $this->error('config_file_missing', 'Requested config file was not found.', Status::NOT_FOUND);
        }

        return $this->serveJsonFile($request, $targetPath);
    }

    public function maps(ServerRequestInterface $request): ResponseInterface
    {
        $cfg = $this->resolveCfgParam($request);
        return $this->servePayload($request, $this->loadAggregatedMaps($cfg));
    }

    public function map(ServerRequestInterface $request, CurrentRoute $currentRoute): ResponseInterface
    {
        $idRaw = (string)($currentRoute->getArgument('id') ?? '');
        if (!ctype_digit($idRaw)) {
            return $this->error('invalid_map_id', 'Map ID must be a non-negative integer.', Status::BAD_REQUEST);
        }

        $mapId = (int)$idRaw;
        $padded = sprintf('%02d', $mapId);
        $cfg = (int)($request->getQueryParams()['cfg'] ?? 1);
        $cfgDir = $this->gameRoot . "/gamedata/config/maps_{$cfg}";
        $candidates = [
            $cfgDir . "/map_{$padded}.json",
            $cfgDir . "/map_{$mapId}.json",
            $this->gameRoot . "/gamedata/config/maps_1/map_{$padded}.json",
            $this->gameRoot . "/gamedata/config/maps_1/map_{$mapId}.json",
        ];
        $targetPath = '';
        foreach ($candidates as $candidate) {
            if (is_file($candidate)) {
                $targetPath = $candidate;
                break;
            }
        }
        if ($targetPath === '') {
            return $this->error('map_not_found', 'Requested map branch JSON does not exist.', Status::NOT_FOUND);
        }

        return $this->serveJsonFile($request, $targetPath);
    }

    private function resolveCfgParam(ServerRequestInterface $request): int
    {
        $cfg = (int)($request->getQueryParams()['cfg'] ?? 1);
        return $cfg > 0 ? $cfg : 1;
    }

    /**
     * @param array<string, mixed> $payload
     */
    private function servePayload(ServerRequestInterface $request, array $payload): ResponseInterface
    {
        $json = (string)json_encode($payload, JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES);
        return $this->serveRawJson($request, $json);
    }

    private function serveJsonFile(ServerRequestInterface $request, string $path): ResponseInterface
    {
        return $this->serveRawJson($request, (string)file_get_contents($path));
    }

    private function serveRawJson(ServerRequestInterface $request, string $rawJson): ResponseInterface
    {
        $etag = '"' . sha1($rawJson) . '"';

        if ($this->etagMatches($request, $etag)) {
            return $this->notModifiedResponse($etag);
        }

        $response = $this->psrResponseFactory->createResponse(Status::OK);
        $response->getBody()->write($rawJson);
        return $response
            ->withHeader('Content-Type', 'application/json; charset=UTF-8')
            ->withHeader('ETag', $etag)
            ->withHeader('Cache-Control', 'public, max-age=300');
    }

    private function etagMatches(ServerRequestInterface $request, string $etag): bool
    {
        $header = trim($request->getHeaderLine('If-None-Match'));
        if ($header === '') {
            return false;
        }
        foreach (array_map('trim', explode(',', $header)) as $candidate) {
            if ($candidate === $etag || $candidate === 'W/' . $etag || trim($candidate, '"') === trim($etag, '"')) {
                return true;
            }
        }
        return false;
    }

    private function notModifiedResponse(string $etag): ResponseInterface
    {
        return $this->psrResponseFactory
            ->createResponse(Status::NOT_MODIFIED)
            ->withHeader('ETag', $etag)
            ->withHeader('Cache-Control', 'public, max-age=300');
    }

    /**
     * @return array<string, mixed>
     */
    private function loadPublicSystemMeta(int $cfg): array
    {
        $gameRoot = rtrim($this->gameRoot, '/\\') . '/';
        $sysVars = $this->loadPhpVars($gameRoot . 'gamedata/system.php');
        $resVars = $this->loadPhpVarsWithFallback(
            $gameRoot . "gamedata/cache/resources_{$cfg}.php",
            $gameRoot . 'gamedata/cache/resources_1.php'
        );
        $tooltipVars = $this->loadPhpVarsWithFallback(
            $gameRoot . "gamedata/cache/tooltip_{$cfg}.php",
            $gameRoot . 'gamedata/cache/tooltip_1.php'
        );

        $plsinfo = [];
        $hplsinfo = [];
        $meta = $this->loadJsonWithFallback(
            $gameRoot . "gamedata/config/map_meta_{$cfg}.json",
            $gameRoot . 'gamedata/config/map_meta_1.json'
        );
        if ($meta !== null) {
            $plsinfo = $meta['plsinfo'] ?? [];
            $hplsinfo = $meta['hplsinfo'] ?? [];
            if ($plsinfo === [] && is_array($meta['maps'] ?? null)) {
                foreach ($meta['maps'] as $idx => $branches) {
                    if (is_array($branches) && isset($branches[0]) && is_array($branches[0])) {
                        $plsinfo[(int)$idx] = (string)($branches[0]['plsinfo'] ?? '');
                    }
                }
            }
        }

        return [
            'cfg' => $cfg,
            'gameVersion' => (string)($sysVars['gameversion'] ?? ''),
            'gametitle' => $this->stripText((string)($resVars['gametitle'] ?? 'ACFUN 大 逃 杀')),
            'iconlimit' => (int)($sysVars['iconlimit'] ?? 20),
            'roomModes' => is_array($sysVars['roommodes'] ?? null) ? $sysVars['roommodes'] : [],
            'gstate' => $this->stripLabels($resVars['gstate'] ?? []),
            'gwin' => $this->stripLabels($resVars['gwin'] ?? []),
            'sexinfo' => $resVars['sexinfo'] ?? [],
            'clubinfo' => $this->stripLabels($resVars['clubinfo'] ?? []),
            'weatherinfo' => $this->stripLabels($resVars['wthinfo'] ?? []),
            'typeinfo' => $this->stripLabels($resVars['typeinfo'] ?? []),
            'iteminfo' => $this->stripLabels($resVars['iteminfo'] ?? []),
            'itemspkinfo' => $this->stripLabels($resVars['itemspkinfo'] ?? []),
            'infinfo' => $this->stripLabels($resVars['infinfo'] ?? []),
            'poseinfo' => $this->stripLabels($resVars['poseinfo'] ?? []),
            'tacinfo' => $this->stripLabels($resVars['tacinfo'] ?? []),
            'posetips' => $this->stripLabels($tooltipVars['posetips'] ?? []),
            'tactips' => $this->stripLabels($tooltipVars['tactips'] ?? []),
            'horizoninfo' => $this->stripLabels($resVars['horizoninfo'] ?? []),
            'apose' => array_values($resVars['apose'] ?? []),
            'atac' => array_values($resVars['atac'] ?? []),
            'shops' => array_values($resVars['shops'] ?? []),
            'hospitals' => array_values($resVars['hospitals'] ?? []),
            'depots' => array_values($resVars['depots'] ?? []),
            'plsinfo' => $plsinfo,
            'hplsinfo' => $hplsinfo,
        ];
    }

    /**
     * @return array<string, mixed>
     */
    private function loadAggregatedMaps(int $cfg): array
    {
        $gameRoot = rtrim($this->gameRoot, '/\\') . '/';
        $resVars = $this->loadPhpVarsWithFallback(
            $gameRoot . "gamedata/cache/resources_{$cfg}.php",
            $gameRoot . 'gamedata/cache/resources_1.php'
        );
        $combatCfg = $this->loadJsonWithFallback(
            $gameRoot . "gamedata/config/combatcfg_{$cfg}.json",
            $gameRoot . 'gamedata/config/combatcfg_1.json'
        );
        $spawnRules = $this->loadJsonWithFallback(
            $gameRoot . "gamedata/config/spawn_rules_{$cfg}.json",
            $gameRoot . 'gamedata/config/spawn_rules_1.json'
        );

        $baseFiles = glob($gameRoot . 'gamedata/config/maps_1/map_*.json') ?: [];
        $cfgDir = $gameRoot . "gamedata/config/maps_{$cfg}/";
        if ($baseFiles === [] && is_dir($cfgDir)) {
            $baseFiles = glob($cfgDir . 'map_*.json') ?: [];
        }
        sort($baseFiles, SORT_STRING);

        $maps = [];
        foreach ($baseFiles as $baseFile) {
            $fileName = basename($baseFile);
            $overridePath = $cfgDir . $fileName;
            $raw = $this->loadJsonWithFallback($overridePath, $baseFile);
            if ($raw === null || !isset($raw['mid'])) {
                continue;
            }
            $mid = (int)$raw['mid'];
            $branches = [];
            foreach ((array)($raw['branches'] ?? []) as $branch) {
                if (!is_array($branch)) {
                    continue;
                }
                if (isset($branch['areainfo']) && is_string($branch['areainfo'])) {
                    $branch['areainfo'] = $this->stripText($branch['areainfo']);
                }
                $branches[] = $branch;
            }
            $maps[(string)$mid] = [
                'mid' => $mid,
                'branches' => $branches,
            ];
        }

        return [
            'cfg' => $cfg,
            'findRateBase' => 40,
            'plsFindModifier' => is_array($combatCfg['pls_find_modifier'] ?? null) ? $combatCfg['pls_find_modifier'] : [],
            'shops' => array_values($resVars['shops'] ?? []),
            'hospitals' => array_values($resVars['hospitals'] ?? []),
            'depots' => array_values($resVars['depots'] ?? []),
            'gameMapsMode' => $spawnRules['game_maps_mode'] ?? null,
            'eventNames' => [
                'mask_stranger' => '面具怪人',
                'crash_girl' => '撞人的少女',
                'slip_pool' => '脚滑落水',
                'hammer' => '大锤袭击',
                'crows' => '乌鸦群袭',
                'youkai' => '妖怪袭击',
                'pikachu' => '野生皮卡丘',
                'angel_barrage' => '天使部队演习',
                'kagari_graveyard' => '篝火之瞳',
                'kagari_hill' => '篝火少女',
                'valhalla_gate' => '英灵殿之门',
            ],
            'maps' => $maps,
        ];
    }

    /**
     * @return array<string, mixed>
     */
    private function loadTitlesMeta(): array
    {
        $gameRoot = rtrim($this->gameRoot, '/\\') . '/';
        $vars = $this->loadPhpVars($gameRoot . 'gamedata/cache/titles_1.php');
        $titlesList = is_array($vars['titles_list'] ?? null) ? $vars['titles_list'] : [];
        $titleDesc = is_array($vars['title_desc'] ?? null) ? $vars['title_desc'] : [];
        $titleValid = is_array($vars['title_valid'] ?? null) ? $vars['title_valid'] : [];

        $entries = [];
        foreach ($titlesList as $id => $titleName) {
            $descRow = is_array($titleDesc[$id] ?? null) ? $titleDesc[$id] : [];
            $entries[] = [
                'id' => is_numeric($id) ? (int)$id : (string)$id,
                'name' => $this->stripText((string)$titleName),
                'className' => (string)($descRow['class'] ?? ''),
                'desc' => isset($descRow['title']) ? $this->stripText((string)$descRow['title']) : '',
                'valid' => isset($titleValid[$id]) && is_array($titleValid[$id]) ? $this->stripLabels($titleValid[$id]) : null,
            ];
        }

        return [
            'count' => count($entries),
            'titles' => $entries,
        ];
    }

    /**
     * @return array<string, mixed>
     */
    private function loadClubSkillsMeta(int $cfg): array
    {
        $gameRoot = rtrim($this->gameRoot, '/\\') . '/';
        $resVars = $this->loadPhpVarsWithFallback(
            $gameRoot . "gamedata/cache/resources_{$cfg}.php",
            $gameRoot . 'gamedata/cache/resources_1.php'
        );
        $skillVars = $this->loadPhpVarsWithFallback(
            $gameRoot . "gamedata/cache/clubskills_{$cfg}.php",
            $gameRoot . 'gamedata/cache/clubskills_1.php'
        );

        $rawSkills = is_array($skillVars['cskills'] ?? null) ? $skillVars['cskills'] : [];
        $skills = [];
        foreach ($rawSkills as $skId => $def) {
            if (!is_array($def)) {
                continue;
            }
            $skills[(string)$skId] = $this->stripLabels([
                'id' => (string)$skId,
                'name' => (string)($def['name'] ?? $skId),
                'tags' => array_values((array)($def['tags'] ?? [])),
                'desc' => (string)($def['desc'] ?? ''),
                'bdesc' => (string)($def['bdesc'] ?? ''),
                'maxlvl' => $def['maxlvl'] ?? null,
                'cost' => $def['cost'] ?? null,
                'input' => $def['input'] ?? null,
                'numInput' => !empty($def['num_input']),
                'choice' => $def['choice'] ?? null,
            ]);
        }

        return [
            'cfg' => $cfg,
            'clubs' => $this->stripLabels($resVars['clubinfo'] ?? []),
            'clubSkills' => $skillVars['club_skillslist'] ?? [],
            'blacklist' => $skillVars['cskills_blist'] ?? [],
            'whitelist' => $skillVars['cskills_wlist'] ?? [],
            'tags' => $this->stripLabels($skillVars['cskills_tags'] ?? []),
            'skills' => $skills,
        ];
    }

    /**
     * @return array<string, mixed>
     */
    private function loadVnMixMeta(int $cfg): array
    {
        $gameRoot = rtrim($this->gameRoot, '/\\') . '/';
        $vars = $this->loadPhpVarsWithFallback(
            $gameRoot . "gamedata/cache/vnmixitem_{$cfg}.php",
            $gameRoot . 'gamedata/cache/vnmixitem_1.php'
        );
        $rawList = is_array($vars['vn_mixinfo'] ?? null) ? $vars['vn_mixinfo'] : [];
        $recipes = [];
        foreach ($rawList as $mix) {
            if (!is_array($mix) || ($mix['class'] ?? '') === 'hidden') {
                continue;
            }
            $recipes[] = $this->stripLabels($mix);
        }

        return [
            'cfg' => $cfg,
            'count' => count($recipes),
            'recipes' => $recipes,
        ];
    }

    /**
     * Structured NPC encyclopedia matching legacy `helpnpc.php` groups + verified `img/n_{icon}.gif` & hover `a.` icon resolution.
     *
     * @return array<string, mixed>
     */
    private function loadNpcHelpMeta(int $cfg): array
    {
        $gameRoot = rtrim($this->gameRoot, '/\\') . '/';
        $npcDictJson = $this->loadJsonWithFallback(
            $gameRoot . "gamedata/config/npc_dict_{$cfg}.json",
            $gameRoot . 'gamedata/config/npc_dict_1.json'
        );
        $rawDict = is_array($npcDictJson['npcdict'] ?? null) ? $npcDictJson['npcdict'] : [];

        $resVars = $this->loadPhpVarsWithFallback(
            $gameRoot . "gamedata/cache/resources_{$cfg}.php",
            $gameRoot . 'gamedata/cache/resources_1.php'
        );
        $tooltipVars = $this->loadPhpVarsWithFallback(
            $gameRoot . "gamedata/cache/tooltip_{$cfg}.php",
            $gameRoot . 'gamedata/cache/tooltip_1.php'
        );
        $mapMeta = $this->loadJsonWithFallback(
            $gameRoot . "gamedata/config/map_meta_{$cfg}.json",
            $gameRoot . 'gamedata/config/map_meta_1.json'
        );

        $plsinfo = [];
        if (is_array($mapMeta['plsinfo'] ?? null)) {
            foreach ($mapMeta['plsinfo'] as $k => $v) {
                $plsinfo[(int)$k] = $this->stripText((string)$v);
            }
        }
        if (is_array($mapMeta['hplsinfo'] ?? null)) {
            foreach ($mapMeta['hplsinfo'] as $hgroup) {
                if (is_array($hgroup)) {
                    foreach ($hgroup as $k => $v) {
                        $plsinfo[(int)$k] = $this->stripText((string)$v);
                    }
                }
            }
        }

        $typeinfo = $this->stripLabels($resVars['typeinfo'] ?? []);
        $clubinfo = $this->stripLabels($resVars['clubinfo'] ?? []);
        $poseinfo = $this->stripLabels($resVars['poseinfo'] ?? []);
        $tacinfo = $this->stripLabels($resVars['tacinfo'] ?? []);
        $posetips = $this->stripLabels($tooltipVars['posetips'] ?? []);
        $tactips = $this->stripLabels($tooltipVars['tactips'] ?? []);
        $iteminfo = $this->stripLabels($resVars['iteminfo'] ?? []);
        $itemspkinfo = $this->stripLabels($resVars['itemspkinfo'] ?? []);
        $imgDir = $gameRoot . 'public/img/';

        // Exact section mapping from legacy helpnpc.php + npchelp.htm
        $sectionDefs = [
            ['key' => 'ty1', 'title' => '全息幻象 & 英灵殿', 'refs' => [[1, 'sub'], [88, 'sub']]],
            ['key' => 'ty5', 'title' => '各路援军', 'refs' => [[2, 'asub']]],
            ['key' => 'ty2', 'title' => '红暮 & 蓝凝（一般模式）', 'refs' => [[5, 'asub'], [6, 'asub']]],
            ['key' => 'ty2a', 'title' => '真·红暮 & 真·蓝凝', 'refs' => [[19, 'asub']]],
            ['key' => 'ty3', 'title' => '真职人', 'refs' => [[11, 'asub']]],
            ['key' => 'ty4', 'title' => '执法者', 'refs' => [[90, 'sub'], [92, 'sub']]],
            ['key' => 'ty6', 'title' => '女主（第一形态）', 'refs' => [[14, 'sub'], [4, 'sub']]],
            ['key' => 'ty6e', 'title' => '女主（第二形态）', 'refs' => [[14, 'esub']]],
            ['key' => 'ty7', 'title' => '黑幕（第一阶段）', 'refs' => [[13, 'asub']]],
            ['key' => 'ty8', 'title' => '黑幕（第二阶段）', 'refs' => [[15, 'asub']]],
            ['key' => 'ty11', 'title' => '电掣（第一形态）', 'refs' => [[89, 'asub']]],
            ['key' => 'ty11e', 'title' => '电掣（第二形态）', 'refs' => [[89, 'esub']]],
            ['key' => 'ty9', 'title' => '死斗特殊NPC', 'refs' => [[22, 'sub']]],
            ['key' => 'ty10', 'title' => '虚拟意识', 'refs' => [[21, 'sub']]],
            ['key' => 'ty12', 'title' => '保镖', 'refs' => [[24, 'sub']]],
            ['key' => 'ty25a', 'title' => '佣兵', 'refs' => [[25, 'asub']]],
        ];

        $groups = [];
        $totalNpcs = 0;

        foreach ($sectionDefs as $sec) {
            $typesPayload = [];
            foreach ($sec['refs'] as [$typeId, $srcFilter]) {
                $bucket = $rawDict[(string)$typeId] ?? null;
                if (!is_array($bucket)) {
                    continue;
                }
                $entries = [];
                foreach ($bucket as $npcName => $rawNpc) {
                    if (!is_array($rawNpc)) {
                        continue;
                    }
                    $src = (string)($rawNpc['source'] ?? 'sub');
                    if ($src !== $srcFilter) {
                        continue;
                    }
                    $entries[] = $this->formatNpcHelpEntry(
                        (string)$npcName,
                        $typeId,
                        $src,
                        $rawNpc,
                        $imgDir,
                        $typeinfo,
                        $clubinfo,
                        $poseinfo,
                        $tacinfo,
                        $posetips,
                        $tactips,
                        $plsinfo,
                        $iteminfo,
                        $itemspkinfo
                    );
                }
                if ($entries !== []) {
                    $totalNpcs += count($entries);
                    $typesPayload[] = [
                        'typeId' => $typeId,
                        'typeLabel' => (string)($typeinfo[$typeId] ?? ('Type ' . $typeId)),
                        'source' => $srcFilter,
                        'npcs' => $entries,
                    ];
                }
            }

            if ($typesPayload !== []) {
                $groups[] = [
                    'key' => $sec['key'],
                    'title' => $sec['title'],
                    'types' => $typesPayload,
                ];
            }
        }

        return [
            'cfg' => $cfg,
            'count' => $totalNpcs,
            'groups' => $groups,
        ];
    }

    /**
     * @param array<string, mixed> $npc
     * @param array<int|string, mixed> $typeinfo
     * @param array<int|string, mixed> $clubinfo
     * @param array<int|string, mixed> $poseinfo
     * @param array<int|string, mixed> $tacinfo
     * @param array<int|string, mixed> $posetips
     * @param array<int|string, mixed> $tactips
     * @param array<int, string> $plsinfo
     * @param array<string, mixed> $iteminfo
     * @param array<string, mixed> $itemspkinfo
     * @return array<string, mixed>
     */
    private function formatNpcHelpEntry(
        string $name,
        int $typeId,
        string $source,
        array $npc,
        string $imgDir,
        array $typeinfo,
        array $clubinfo,
        array $poseinfo,
        array $tacinfo,
        array $posetips,
        array $tactips,
        array $plsinfo,
        array $iteminfo,
        array $itemspkinfo,
    ): array {
        $rawIcon = (string)($npc['icon'] ?? '0');
        [$iconImg, $aiconImg] = $this->resolveNpcIconPaths($rawIcon, $imgDir);

        $gdRaw = (string)($npc['gd'] ?? '');
        $gdLabel = $gdRaw === 'm' ? '男' : ($gdRaw === 'f' ? '女' : '未知');

        $clubId = (int)($npc['club'] ?? 0);
        $clubLabel = $clubId === 99 ? '第一形态' : (string)($clubinfo[$clubId] ?? ('称号#' . $clubId));

        $rawPls = $npc['pls'] ?? 99;
        if (is_array($rawPls)) {
            $plsNames = [];
            foreach ($rawPls as $pid) {
                $plsNames[] = $plsinfo[(int)$pid] ?? (string)$pid;
            }
            $plsLabel = implode('|', $plsNames);
        } elseif ($source === 'esub') {
            $plsLabel = '原地';
        } elseif ((int)$rawPls === 99) {
            $plsLabel = '随机';
        } else {
            $plsLabel = $plsinfo[(int)$rawPls] ?? (string)$rawPls;
        }

        $skillRaw = (string)($npc['skill'] ?? '');
        $hasProf = false;
        foreach (['wp', 'wk', 'wg', 'wc', 'wd', 'wf'] as $pk) {
            if (!empty($npc[$pk])) {
                $hasProf = true;
                break;
            }
        }
        $skillLabel = $hasProf
            ? ($skillRaw !== '' ? $skillRaw . '(?)' : '不定')
            : ($skillRaw !== '' ? $skillRaw : '0');

        $poseId = (int)($npc['pose'] ?? 0);
        $tacId = (int)($npc['tactic'] ?? 0);

        $formatSlot = function (string $prefix, bool $isBag = false) use ($npc, $iteminfo, $itemspkinfo): ?array {
            $nameKey = $prefix;
            $kindKey = $isBag ? str_replace('itm', 'itmk', $prefix) : $prefix . 'k';
            $effKey = $isBag ? str_replace('itm', 'itme', $prefix) : $prefix . 'e';
            $staKey = $isBag ? str_replace('itm', 'itms', $prefix) : $prefix . 's';
            $skKey = $isBag ? str_replace('itm', 'itmsk', $prefix) : $prefix . 'sk';

            $itmName = $this->stripText((string)($npc[$nameKey] ?? ''));
            $sta = $npc[$staKey] ?? 0;
            if ($itmName === '' || (empty($sta) && $sta !== '∞')) {
                return null;
            }
            $kindCode = (string)($npc[$kindKey] ?? '');
            $skCode = (string)($npc[$skKey] ?? '');
            return [
                'slot' => $prefix,
                'name' => $itmName,
                'kind' => $kindCode,
                'kindLabel' => $this->resolveItemKindLabel($kindCode, $iteminfo),
                'e' => (int)($npc[$effKey] ?? 0),
                's' => (string)$sta,
                'sk' => $skCode,
                'skLabel' => $this->resolveItemPropLabels($skCode, $itemspkinfo),
            ];
        };

        $equipment = [];
        foreach (['wep', 'arb', 'arh', 'ara', 'arf', 'art'] as $eqSlot) {
            $equipment[$eqSlot] = $formatSlot($eqSlot, false);
        }

        $bag = [];
        foreach (['itm0', 'itm1', 'itm2', 'itm3', 'itm4', 'itm5', 'itm6'] as $bagSlot) {
            $formatted = $formatSlot($bagSlot, true);
            if ($formatted !== null) {
                $bag[] = $formatted;
            }
        }

        return [
            'name' => $name,
            'typeId' => $typeId,
            'typeLabel' => (string)($typeinfo[$typeId] ?? ''),
            'source' => $source,
            'mode' => (int)($npc['mode'] ?? 1),
            'num' => (int)($npc['num'] ?? $npc['help_count'] ?? 1),
            'gdLabel' => $gdLabel,
            'icon' => $rawIcon,
            'iconImg' => $iconImg,
            'aiconImg' => $aiconImg,
            'lvl' => (int)($npc['lvl'] ?? 0),
            'mhp' => (int)($npc['mhp'] ?? 0),
            'msp' => (int)($npc['msp'] ?? 0),
            'att' => (int)($npc['att'] ?? 0),
            'def' => (int)($npc['def'] ?? 0),
            'money' => (int)($npc['money'] ?? 0),
            'clubLabel' => $clubLabel,
            'plsLabel' => $plsLabel,
            'poseLabel' => (string)($poseinfo[$poseId] ?? (string)$poseId),
            'poseTip' => (string)($posetips[$poseId] ?? ''),
            'tacticLabel' => (string)($tacinfo[$tacId] ?? (string)$tacId),
            'tacticTip' => (string)($tactips[$tacId] ?? ''),
            'skillLabel' => $skillLabel,
            'description' => $this->stripText((string)($npc['description'] ?? '')),
            'equipment' => $equipment,
            'bag' => $bag,
        ];
    }

    /**
     * Resolve authentic PHPDTS NPC avatar path (`npcinfohelp.htm#L20-L24`).
     *
     * @return array{0: string, 1: string}
     */
    private function resolveNpcIconPaths(string $rawIcon, string $imgDir): array
    {
        if ($rawIcon !== '' && is_file($imgDir . $rawIcon)) {
            $alt = str_replace('.', 'a.', $rawIcon);
            return [$rawIcon, ($alt !== $rawIcon && is_file($imgDir . $alt)) ? $alt : ''];
        }
        $base = 'n_' . $rawIcon . '.gif';
        $alt = 'n_' . $rawIcon . 'a.gif';
        return [
            is_file($imgDir . $base) ? $base : 'n_0.gif',
            is_file($imgDir . $alt) ? $alt : '',
        ];
    }

    /**
     * @param array<string, mixed> $iteminfo
     */
    private function resolveItemKindLabel(string $code, array $iteminfo): string
    {
        if ($code === '') {
            return '';
        }
        $best = $code;
        $bestLen = -1;
        foreach ($iteminfo as $prefix => $label) {
            $pStr = (string)$prefix;
            if ($pStr !== '' && strpos($code, $pStr) === 0 && strlen($pStr) > $bestLen) {
                $best = (string)$label;
                $bestLen = strlen($pStr);
            }
        }
        return $best;
    }

    /**
     * @param array<string, mixed> $itemspkinfo
     */
    private function resolveItemPropLabels(string $sk, array $itemspkinfo): string
    {
        if ($sk === '') {
            return '';
        }
        $labels = [];
        $len = strlen($sk);
        for ($i = 0; $i < $len; $i++) {
            $ch = $sk[$i];
            if (isset($itemspkinfo[$ch]) && is_string($itemspkinfo[$ch])) {
                $labels[] = $itemspkinfo[$ch];
            }
        }
        return $labels !== [] ? implode('、', $labels) : $sk;
    }

    /**
     * @return array<string, mixed>
     */
    private function loadPhpVarsWithFallback(string $primary, string $fallback): array
    {
        return $this->loadPhpVars(is_file($primary) ? $primary : $fallback);
    }

    /**
     * @return array<string, mixed>
     */
    private function loadPhpVars(string $path): array
    {
        if (!is_file($path)) {
            return [];
        }
        if (!defined('IN_GAME')) {
            define('IN_GAME', true);
        }
        $loader = static function (string $file): array {
            include $file;
            return get_defined_vars();
        };
        return $loader($path);
    }

    /**
     * @return array<string, mixed>|null
     */
    private function loadJsonWithFallback(string $primary, string $fallback): ?array
    {
        $target = is_file($primary) ? $primary : $fallback;
        if (!is_file($target)) {
            return null;
        }
        $decoded = json_decode((string)file_get_contents($target), true);
        return is_array($decoded) ? $decoded : null;
    }

    /**
     * @param array<int|string, mixed> $map
     * @return array<int|string, mixed>
     */
    private function stripLabels(array $map): array
    {
        $out = [];
        foreach ($map as $k => $v) {
            if (is_string($v)) {
                $out[$k] = $this->stripText($v);
            } elseif (is_array($v)) {
                $out[$k] = $this->stripLabels($v);
            } else {
                $out[$k] = $v;
            }
        }
        return $out;
    }

    /**
     * Load the complete `help_intro.htm` guide body with evaluated tooltip/gamecfg/weather values and SPA-safe interactions.
     *
     * @return array<string, mixed>
     */
    private function loadHelpIntroMeta(int $cfg): array
    {
        $gameRoot = rtrim($this->gameRoot, '/\\') . '/';
        $tplPath = $gameRoot . 'templates/default/help_intro.htm';
        if (!is_file($tplPath)) {
            return ['cfg' => $cfg, 'toc' => [], 'bodyHtml' => ''];
        }

        $resVars = $this->loadPhpVarsWithFallback(
            $gameRoot . "gamedata/cache/resources_{$cfg}.php",
            $gameRoot . 'gamedata/cache/resources_1.php'
        );
        $cfgVars = $this->loadPhpVarsWithFallback(
            $gameRoot . "gamedata/cache/gamecfg_{$cfg}.php",
            $gameRoot . 'gamedata/cache/gamecfg_1.php'
        );
        $tooltipVars = $this->loadPhpVarsWithFallback(
            $gameRoot . "gamedata/cache/tooltip_{$cfg}.php",
            $gameRoot . 'gamedata/cache/tooltip_1.php'
        );
        $combatCfg = $this->loadJsonWithFallback(
            $gameRoot . "gamedata/config/combatcfg_{$cfg}.json",
            $gameRoot . 'gamedata/config/combatcfg_1.json'
        ) ?? [];

        $raw = (string)file_get_contents($tplPath);
        // Cut after `{template header}` and `<div class="subtitle">玩法介绍</div>` and before trailing backindex form
        $startPos = strpos($raw, '<TABLE');
        $endPos = strrpos($raw, '<form method="post" name="backindex"');
        if ($startPos !== false) {
            $raw = $endPos !== false && $endPos > $startPos
                ? substr($raw, $startPos, $endPos - $startPos)
                : substr($raw, $startPos);
        }

        // Remove `{template skillhelp}` and any embedded scripts
        $raw = str_replace('{template skillhelp}', '', $raw);
        $raw = preg_replace('/<script\b[^>]*>.*?<\/script>/is', '', $raw) ?? $raw;

        // Render dynamic weather table loop (`<!--{loop $wthinfo ...}-->...<!--{/loop}-->`)
        $wthinfo = is_array($resVars['wthinfo'] ?? null) ? $resVars['wthinfo'] : [];
        $wAtt = is_array($combatCfg['weather_attack_modifier'] ?? null) ? $combatCfg['weather_attack_modifier'] : [];
        $wDef = is_array($combatCfg['weather_defend_modifier'] ?? null) ? $combatCfg['weather_defend_modifier'] : [];
        $wFind = is_array($combatCfg['weather_find_r'] ?? null) ? $combatCfg['weather_find_r'] : [];
        $wAct = is_array($combatCfg['weather_active_r'] ?? null) ? $combatCfg['weather_active_r'] : [];
        $weatherRows = '';
        foreach ($wthinfo as $wi => $wn) {
            $wiKey = (string)$wi;
            $attVal = (int)($wAtt[$wiKey] ?? 0);
            $defVal = (int)($wDef[$wiKey] ?? 0);
            $fndVal = (int)($wFind[$wiKey] ?? 0);
            $actVal = (int)($wAct[$wiKey] ?? 0);
            $fmtSigned = static function (int $val, string $posCls, string $negCls): string {
                if ($val > 0) {
                    return "<span class=\"{$posCls}\">+{$val}%</span>";
                }
                if ($val < 0) {
                    return "<span class=\"{$negCls}\">{$val}%</span>";
                }
                return "{$val}%";
            };
            $wnStr = (string)$wn;
            $wiInt = (int)$wi;
            if (strpos($wnStr, '雾') !== false || strpos($wnStr, '暴风雪') !== false) {
                $noteHtml = '有雾';
            } elseif ($wiInt === 17) {
                $noteHtml = '玩家在战斗中死亡有10%概率复活；<br>NPC在战斗中死亡有1%概率复活';
            } else {
                $noteHtml = '-';
            }
            $weatherRows .= '<tr>'
                . '<td class="b2"><span>『' . htmlspecialchars($wnStr, ENT_QUOTES, 'UTF-8') . '』</span></td>'
                . '<td class="b3">' . $fmtSigned($attVal, 'lime', 'red') . '</td>'
                . '<td class="b3">' . $fmtSigned($defVal, 'lime', 'red') . '</td>'
                . '<td class="b3">' . $fmtSigned($fndVal, 'clan', 'yellow') . '</td>'
                . '<td class="b3">' . $fmtSigned($actVal, 'clan', 'yellow') . '</td>'
                . '<td class="b3"><span>' . $noteHtml . '</span></td>'
                . '</tr>';
        }
        $raw = preg_replace('/<!--\{eval\s+extract\(engine_config\(\)->getCombatConfig.*?\}\}-->/is', '', $raw) ?? $raw;
        $raw = preg_replace('/<!--\{loop\s+\$wthinfo.*?<!--\{\/loop\}-->/is', $weatherRows, $raw) ?? $raw;

        // Evaluate `$deathlimit` and `$tps_*[...]` placeholders safely via lookup (no eval)
        $deathlimit = (string)($cfgVars['deathlimit'] ?? 50);
        $raw = str_replace('$deathlimit', $deathlimit, $raw);

        $tpsIk = is_array($tooltipVars['tps_ik'] ?? null) ? $tooltipVars['tps_ik'] : [];
        $tpsIsk = is_array($tooltipVars['tps_isk'] ?? null) ? $tooltipVars['tps_isk'] : [];
        $tpsNames = is_array($tooltipVars['tps_names'] ?? null) ? $tooltipVars['tps_names'] : [];
        $tpsName = is_array($tooltipVars['tps_name'] ?? null) ? $tooltipVars['tps_name'] : [];

        $raw = preg_replace_callback('/\$tps_ik\[[\'"]([^\'"]+)[\'"]\]\[[\'"]title[\'"]\]/', static function (array $m) use ($tpsIk): string {
            return htmlspecialchars((string)($tpsIk[$m[1]]['title'] ?? ''), ENT_QUOTES, 'UTF-8');
        }, $raw) ?? $raw;
        $raw = preg_replace_callback('/\$tps_isk\[[\'"]([^\'"]+)[\'"]\]\[[\'"]title[\'"]\]/', static function (array $m) use ($tpsIsk): string {
            return htmlspecialchars((string)($tpsIsk[$m[1]]['title'] ?? ''), ENT_QUOTES, 'UTF-8');
        }, $raw) ?? $raw;
        $raw = preg_replace_callback('/\$tps_names\[(\d+)\]\[[\'"]title[\'"]\]/', static function (array $m) use ($tpsNames): string {
            return htmlspecialchars((string)($tpsNames[(int)$m[1]]['title'] ?? ''), ENT_QUOTES, 'UTF-8');
        }, $raw) ?? $raw;
        $raw = preg_replace_callback('/\$tps_name\[[\'"]([^\'"]+)[\'"]\]\[[\'"]title[\'"]\]/', static function (array $m) use ($tpsName): string {
            return htmlspecialchars((string)($tpsName[$m[1]]['title'] ?? ''), ENT_QUOTES, 'UTF-8');
        }, $raw) ?? $raw;

        // Convert inline modal JS triggers into declarative data-* attributes for safe SPA handling
        $raw = preg_replace(
            '/<input\b[^>]*onclick=["\']showModalDialog\(\$\([\'"](skillhelp-c\d+)[\'"]\)\);?["\'][^>]*>/i',
            '<button type="button" class="cmdbutton dts-classic-btn" data-skill-dialog="$1">点击查看称号技能</button>',
            $raw
        ) ?? $raw;
        $raw = preg_replace(
            '/<input\b[^>]*onclick=["\']showModalDialog\(\$\([\'"]ty25a[\'"]\)\);?["\'][^>]*>/i',
            '<button type="button" class="cmdbutton dts-classic-btn" data-nav="/help/npc">雇佣兵图鉴</button>',
            $raw
        ) ?? $raw;
        $raw = preg_replace('/\s+on[a-z]+\s*=\s*(?:"[^"]*"|\'[^\']*\')/i', '', $raw) ?? $raw;

        // Route internal legacy PHP links cleanly to SPA help routes
        $raw = preg_replace('/href=["\']helpmix\.php["\']/i', 'href="#/help/mix" data-nav="/help/mix"', $raw) ?? $raw;
        $raw = preg_replace('/href=["\']helpnpc\.php["\']/i', 'href="#/help/npc" data-nav="/help/npc"', $raw) ?? $raw;
        $raw = preg_replace('/href=["\']maphelp\.php["\']/i', 'href="#/help/map" data-nav="/help/map"', $raw) ?? $raw;

        // Extract section TOC anchors
        $toc = [];
        if (preg_match_all('/<a\s+name=["\']([^"\']+)["\']>\s*<span[^>]*>(.*?)<\/span>/is', $raw, $tocMatches, PREG_SET_ORDER)) {
            foreach ($tocMatches as $tm) {
                $toc[] = [
                    'id' => (string)$tm[1],
                    'title' => $this->stripText((string)$tm[2]),
                ];
            }
        }

        return [
            'cfg' => $cfg,
            'toc' => $toc,
            'bodyHtml' => trim($raw),
        ];
    }

    private function stripText(string $html): string
    {
        $text = preg_replace('/<br\s*\/?>/i', "\n", $html);
        $plain = html_entity_decode(strip_tags((string)$text), ENT_QUOTES | ENT_HTML5, 'UTF-8');
        $lines = array_map(static fn (string $line): string => trim($line), explode("\n", $plain));
        return trim(implode("\n", array_filter($lines, static fn (string $l): bool => $l !== '')));
    }
}
