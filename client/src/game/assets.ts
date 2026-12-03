import { Assets, Texture } from 'pixi.js';

export type BiomeId =
  | 'moonless'
  | 'daisy_forest'
  | 'school_urban'
  | 'shrine_eastern'
  | 'scifi_facility'
  | 'snow_frost'
  | 'wasteland_grave';

export interface BiomeVisualStyle {
  id: BiomeId;
  label: string;
  gridColor: number;
  bushFill: number;
  bushStroke: number;
}

const BIOME_STYLES: Record<BiomeId, BiomeVisualStyle> = {
  moonless: {
    id: 'moonless',
    label: '无月虚空',
    gridColor: 0x334155,
    bushFill: 0x166534,
    bushStroke: 0x4ade80,
  },
  daisy_forest: {
    id: 'daisy_forest',
    label: '风祭林地 / 雏菊之丘',
    gridColor: 0x1e3a2f,
    bushFill: 0x14532d,
    bushStroke: 0x86efac,
  },
  school_urban: {
    id: 'school_urban',
    label: '学园都市 / 城镇',
    gridColor: 0x44403c,
    bushFill: 0x1e4d38,
    bushStroke: 0x6ee7b7,
  },
  shrine_eastern: {
    id: 'shrine_eastern',
    label: '守矢 / 白穗神社',
    gridColor: 0x2f3e34,
    bushFill: 0x14532d,
    bushStroke: 0x4ade80,
  },
  scifi_facility: {
    id: 'scifi_facility',
    label: '收容设施 / 机库',
    gridColor: 0x164e63,
    bushFill: 0x0f4c5c,
    bushStroke: 0x38bdf8,
  },
  snow_frost: {
    id: 'snow_frost',
    label: '雪之镇 / 幻想世界',
    gridColor: 0x334155,
    bushFill: 0x1e3a5f,
    bushStroke: 0x7dd3fc,
  },
  wasteland_grave: {
    id: 'wasteland_grave',
    label: '键刃墓场 / 荒原',
    gridColor: 0x451a03,
    bushFill: 0x451a03,
    bushStroke: 0xd97706,
  },
};

const MAP_BIOME_TABLE: Record<number, BiomeId> = {
  0: 'moonless',
  1: 'moonless',
  2: 'school_urban',
  3: 'snow_frost',
  4: 'wasteland_grave',
  5: 'scifi_facility',
  6: 'daisy_forest',
  7: 'school_urban',
  8: 'shrine_eastern',
  9: 'wasteland_grave',
  10: 'wasteland_grave',
  11: 'school_urban',
  12: 'school_urban',
  13: 'wasteland_grave',
  14: 'school_urban',
  15: 'shrine_eastern',
  16: 'daisy_forest',
  17: 'school_urban',
  18: 'school_urban',
  19: 'scifi_facility',
  20: 'school_urban',
  21: 'school_urban',
  22: 'daisy_forest',
  23: 'snow_frost',
  24: 'moonless',
  25: 'daisy_forest',
  26: 'wasteland_grave',
  27: 'school_urban',
  28: 'scifi_facility',
  29: 'daisy_forest',
  30: 'scifi_facility',
  31: 'scifi_facility',
  32: 'scifi_facility',
  33: 'daisy_forest',
  34: 'moonless',
};

export function getBiomeForMap(mapId: number): BiomeVisualStyle {
  const id = MAP_BIOME_TABLE[mapId] ?? 'moonless';
  return BIOME_STYLES[id];
}

export type ItemIconKey =
  | 'wep_wk_blade'
  | 'wep_wk_sword'
  | 'wep_wk_rapier'
  | 'wep_wk_claw'
  | 'wep_wp_club'
  | 'wep_wp_heavy_club'
  | 'wep_wp_gauntlet'
  | 'wep_wp_whip'
  | 'wep_wp_brick'
  | 'wep_wg_semi'
  | 'wep_wg_burst'
  | 'wep_wg_shotgun'
  | 'wep_wg_gas'
  | 'wep_wg_laser'
  | 'wep_wg_cannon'
  | 'wep_wj_heavy'
  | 'wep_wc_flat'
  | 'wep_wc_lob'
  | 'wep_wc_card'
  | 'wep_wb_bow'
  | 'wep_wd_mine'
  | 'wep_wf_orb'
  | 'wep_compound'
  | 'item_armor'
  | 'item_accessory'
  | 'item_heal'
  | 'item_potion'
  | 'item_ammo'
  | 'item_special';

const ITEM_ICON_KEYS: ItemIconKey[] = [
  'wep_wk_blade',
  'wep_wk_sword',
  'wep_wk_rapier',
  'wep_wk_claw',
  'wep_wp_club',
  'wep_wp_heavy_club',
  'wep_wp_gauntlet',
  'wep_wp_whip',
  'wep_wp_brick',
  'wep_wg_semi',
  'wep_wg_burst',
  'wep_wg_shotgun',
  'wep_wg_gas',
  'wep_wg_laser',
  'wep_wg_cannon',
  'wep_wj_heavy',
  'wep_wc_flat',
  'wep_wc_lob',
  'wep_wc_card',
  'wep_wb_bow',
  'wep_wd_mine',
  'wep_wf_orb',
  'wep_compound',
  'item_armor',
  'item_accessory',
  'item_heal',
  'item_potion',
  'item_ammo',
  'item_special',
];

const WEAPON_CLASS_TO_ICON: Record<string, ItemIconKey> = {
  wk_blade: 'wep_wk_blade',
  wk_default: 'wep_wk_blade',
  wk_sword: 'wep_wk_sword',
  wk_rapier: 'wep_wk_rapier',
  wk_claw: 'wep_wk_claw',
  wp_club: 'wep_wp_club',
  wp_default: 'wep_wp_club',
  wp_heavy_club: 'wep_wp_heavy_club',
  wp_gauntlet: 'wep_wp_gauntlet',
  wp_whip: 'wep_wp_whip',
  wp_brick: 'wep_wp_brick',
  wn_unarmed: 'wep_wp_gauntlet',
  wg_semi: 'wep_wg_semi',
  wg_default: 'wep_wg_semi',
  wg_burst: 'wep_wg_burst',
  wg_shotgun: 'wep_wg_shotgun',
  wg_gas: 'wep_wg_gas',
  wg_laser: 'wep_wg_laser',
  wg_cannon: 'wep_wg_cannon',
  wj_heavy: 'wep_wj_heavy',
  wc_flat: 'wep_wc_flat',
  wc_default: 'wep_wc_flat',
  wc_lob: 'wep_wc_lob',
  wc_card: 'wep_wc_card',
  wb_bow: 'wep_wb_bow',
  wb_default: 'wep_wb_bow',
  wd_mine: 'wep_wd_mine',
  wd_default: 'wep_wd_mine',
  wf_orb: 'wep_wf_orb',
  wf_default: 'wep_wf_orb',
  w_compound: 'wep_compound',
};

const DIRECTIONAL_ICONS = new Set<ItemIconKey>([
  'wep_wk_blade',
  'wep_wk_sword',
  'wep_wk_rapier',
  'wep_wk_claw',
  'wep_wp_club',
  'wep_wp_heavy_club',
  'wep_wp_gauntlet',
  'wep_wp_whip',
  'wep_wg_semi',
  'wep_wg_burst',
  'wep_wg_shotgun',
  'wep_wg_gas',
  'wep_wg_laser',
  'wep_wg_cannon',
  'wep_wj_heavy',
  'wep_wc_flat',
  'wep_wb_bow',
]);

export function resolveItemIconKey(item: { kind?: string; weaponClass?: string; name?: string }): ItemIconKey {
  const wc = (item.weaponClass ?? '').trim();
  if (wc) {
    if (WEAPON_CLASS_TO_ICON[wc]) return WEAPON_CLASS_TO_ICON[wc];
    if (wc.startsWith('wf_')) return 'wep_wf_orb';
  }
  const k = (item.kind ?? '').trim();
  if (k.startsWith('WGK') || k.startsWith('WCF') || k.startsWith('WCP') || k.startsWith('WKF') || k.startsWith('WKP') || k.startsWith('WFK') || k.startsWith('WDG') || k.startsWith('WDF')) {
    return 'wep_compound';
  }
  if (/^WC\d{2}$/.test(k)) return 'wep_wc_card';
  if (/^WK\d{2}$/.test(k)) return 'wep_wk_blade';
  if (k.startsWith('WK')) return 'wep_wk_blade';
  if (k.startsWith('WP')) return (item.name ?? '').includes('砖') ? 'wep_wp_brick' : 'wep_wp_club';
  if (k.startsWith('WG')) return 'wep_wg_semi';
  if (k.startsWith('WJ')) return 'wep_wj_heavy';
  if (k.startsWith('WC')) return 'wep_wc_flat';
  if (k.startsWith('WD')) return 'wep_wd_mine';
  if (k.startsWith('WF')) return 'wep_wf_orb';
  if (k.startsWith('WB')) return 'wep_wb_bow';
  if (k.startsWith('W')) return 'wep_compound';
  if (k.startsWith('D')) return 'item_armor';
  if (k.startsWith('A') || k.startsWith('ss')) return 'item_accessory';
  if (k.startsWith('GB') || k === 'GA') return 'item_ammo';
  if (k.startsWith('H') || k.startsWith('P')) return 'item_heal';
  if (k.startsWith('M') || k.startsWith('C')) return 'item_potion';
  return 'item_special';
}

export function isDirectionalWeaponIcon(key: ItemIconKey): boolean {
  return DIRECTIONAL_ICONS.has(key);
}

export function resolveSwingWeaponTexture(
  reg: SpriteRegistry,
  subKind?: string,
  kind?: string,
): Texture | null {
  const wc = (subKind ?? '').trim();
  if (wc && WEAPON_CLASS_TO_ICON[wc]) {
    const k = WEAPON_CLASS_TO_ICON[wc];
    if (reg.itemIcons[k]) return reg.itemIcons[k]!;
  }
  const fallbackKey = resolveItemIconKey({ kind, weaponClass: subKind });
  return reg.itemIcons[fallbackKey] ?? null;
}

export interface SpriteRegistry {
  groundMoonless: Texture | null;
  coverCrate: Texture | null;
  chestSupply: Texture | null;
  propCorpse: Texture | null;
  grassBushPatch: Texture | null;
  grassBushPatchV: Texture | null;
  vfxExplosionFire: Texture | null;
  vfxExplosionRing: Texture | null;
  vfxSplashBurst: Texture | null;
  vfxShockRipple: Texture | null;
  itemIcons: Partial<Record<ItemIconKey, Texture>>;
  biomeGrounds: Partial<Record<BiomeId, Texture>>;
  biomeCovers: Partial<Record<BiomeId, Texture>>;
  archWalls: Partial<Record<'urban' | 'shrine' | 'scifi' | 'ruin', Texture>>;
  archFloors: Partial<Record<'wood' | 'tile' | 'metal', Texture>>;
  archProps: Partial<Record<'torii' | 'fountain' | 'tree_forest' | 'tree_sakura' | 'tree_snow' | 'runic_circle', Texture>>;
  portraits: Map<string, Texture>;
}

const loadingPortraits = new Set<string>();

export async function loadArenaTextures(): Promise<SpriteRegistry> {
  const reg: SpriteRegistry = {
    groundMoonless: null,
    coverCrate: null,
    chestSupply: null,
    propCorpse: null,
    grassBushPatch: null,
    grassBushPatchV: null,
    vfxExplosionFire: null,
    vfxExplosionRing: null,
    vfxSplashBurst: null,
    vfxShockRipple: null,
    itemIcons: {},
    biomeGrounds: {},
    biomeCovers: {},
    archWalls: {},
    archFloors: {},
    archProps: {},
    portraits: new Map(),
  };

  const tryLoad = async (url: string, pixelArt = false): Promise<Texture | null> => {
    try {
      const tex = await Assets.load<Texture>(url);
      if (pixelArt && tex?.source) {
        tex.source.scaleMode = 'nearest';
      }
      return tex;
    } catch {
      return null;
    }
  };

  const [
    ground,
    crate,
    chest,
    corpse,
    bushH,
    bushV,
    vfxExpFire,
    vfxExpRing,
    vfxSplash,
    vfxRipple,
    gDaisy,
    gSchool,
    gShrine,
    gScifi,
    gSnow,
    gGrave,
    cDaisy,
    cSchool,
    cShrine,
    cScifi,
    cSnow,
    cGrave,
    wUrban,
    wShrine,
    wScifi,
    wRuin,
    fWood,
    fTile,
    fMetal,
    pTorii,
    pFountain,
    pTreeForest,
    pTreeSakura,
    pTreeSnow,
    pRunic,
    ...iconTexList
  ] = await Promise.all([
    tryLoad('/assets/ground_moonless.png'),
    tryLoad('/assets/prop_cover_crate.png'),
    tryLoad('/assets/prop_chest_supply.png'),
    tryLoad('/assets/props/prop_corpse.png', true),
    tryLoad('/assets/props/grass_bush_patch.png'),
    tryLoad('/assets/props/grass_bush_patch_v.png'),
    tryLoad('/assets/vfx/vfx_explosion_fire.png'),
    tryLoad('/assets/vfx/vfx_explosion_ring.png'),
    tryLoad('/assets/vfx/vfx_splash_burst.png'),
    tryLoad('/assets/vfx/vfx_shock_ripple.png'),
    tryLoad('/assets/tiles/ground_daisy_forest.png'),
    tryLoad('/assets/tiles/ground_school_urban.png'),
    tryLoad('/assets/tiles/ground_shrine_eastern.png'),
    tryLoad('/assets/tiles/ground_scifi_facility.png'),
    tryLoad('/assets/tiles/ground_snow_frost.png'),
    tryLoad('/assets/tiles/ground_wasteland_grave.png'),
    tryLoad('/assets/props/cover_forest_stone.png'),
    tryLoad('/assets/props/cover_school_desk.png'),
    tryLoad('/assets/props/cover_shrine_pillar.png'),
    tryLoad('/assets/props/cover_scifi_unit.png'),
    tryLoad('/assets/props/cover_snow_bench.png'),
    tryLoad('/assets/props/cover_grave_monolith.png'),
    tryLoad('/assets/props/wall_urban.png'),
    tryLoad('/assets/props/wall_shrine.png'),
    tryLoad('/assets/props/wall_scifi.png'),
    tryLoad('/assets/props/wall_ruin.png'),
    tryLoad('/assets/tiles/floor_wood_interior.png'),
    tryLoad('/assets/tiles/floor_tile_interior.png'),
    tryLoad('/assets/tiles/floor_metal_interior.png'),
    tryLoad('/assets/props/prop_torii_gate.png'),
    tryLoad('/assets/props/prop_fountain_plaza.png'),
    tryLoad('/assets/props/prop_tree_canopy.png'),
    tryLoad('/assets/props/prop_tree_sakura.png'),
    tryLoad('/assets/props/prop_tree_snow_pine.png'),
    tryLoad('/assets/props/prop_runic_circle.png'),
    ...ITEM_ICON_KEYS.map((k) => tryLoad(`/assets/items/${k}.png`, true)),
  ]);

  reg.groundMoonless = ground;
  reg.coverCrate = crate;
  reg.chestSupply = chest;
  reg.propCorpse = corpse;
  reg.grassBushPatch = bushH;
  reg.grassBushPatchV = bushV;
  reg.vfxExplosionFire = vfxExpFire;
  reg.vfxExplosionRing = vfxExpRing;
  reg.vfxSplashBurst = vfxSplash;
  reg.vfxShockRipple = vfxRipple;
  ITEM_ICON_KEYS.forEach((k, idx) => {
    const tex = iconTexList[idx];
    if (tex) reg.itemIcons[k] = tex;
  });

  if (ground) reg.biomeGrounds.moonless = ground;
  if (gDaisy) reg.biomeGrounds.daisy_forest = gDaisy;
  if (gSchool) reg.biomeGrounds.school_urban = gSchool;
  if (gShrine) reg.biomeGrounds.shrine_eastern = gShrine;
  if (gScifi) reg.biomeGrounds.scifi_facility = gScifi;
  if (gSnow) reg.biomeGrounds.snow_frost = gSnow;
  if (gGrave) reg.biomeGrounds.wasteland_grave = gGrave;

  if (crate) reg.biomeCovers.moonless = crate;
  if (cDaisy) reg.biomeCovers.daisy_forest = cDaisy;
  if (cSchool) reg.biomeCovers.school_urban = cSchool;
  if (cShrine) reg.biomeCovers.shrine_eastern = cShrine;
  if (cScifi) reg.biomeCovers.scifi_facility = cScifi;
  if (cSnow) reg.biomeCovers.snow_frost = cSnow;
  if (cGrave) reg.biomeCovers.wasteland_grave = cGrave;

  if (wUrban) reg.archWalls.urban = wUrban;
  if (wShrine) reg.archWalls.shrine = wShrine;
  if (wScifi) reg.archWalls.scifi = wScifi;
  if (wRuin) reg.archWalls.ruin = wRuin;

  if (fWood) reg.archFloors.wood = fWood;
  if (fTile) reg.archFloors.tile = fTile;
  if (fMetal) reg.archFloors.metal = fMetal;

  if (pTorii) reg.archProps.torii = pTorii;
  if (pFountain) reg.archProps.fountain = pFountain;
  if (pTreeForest) reg.archProps.tree_forest = pTreeForest;
  if (pTreeSakura) reg.archProps.tree_sakura = pTreeSakura;
  if (pTreeSnow) reg.archProps.tree_snow = pTreeSnow;
  if (pRunic) reg.archProps.runic_circle = pRunic;

  return reg;
}

export function getOrLoadPortrait(reg: SpriteRegistry, avatarFile: string): Texture | null {
  const key = avatarFile || 'f_0.gif';
  const cached = reg.portraits.get(key);
  if (cached) return cached;
  if (loadingPortraits.has(key)) return null;

  loadingPortraits.add(key);
  const img = new Image();
  img.crossOrigin = 'anonymous';
  img.onload = () => {
    try {
      reg.portraits.set(key, Texture.from(img));
    } catch {
      // Skip if texture creation fails
    } finally {
      loadingPortraits.delete(key);
    }
  };
  img.onerror = () => {
    loadingPortraits.delete(key);
  };
  img.src = `/img/${key}`;
  return null;
}
