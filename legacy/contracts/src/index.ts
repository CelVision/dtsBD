export interface ApiErrorEnvelope {
  error: {
    code: string;
    message: string;
    details?: Record<string, unknown>;
  };
}

export interface HealthPayload {
  service: string;
  protocol: 'phpdts.v2';
  status: 'ok' | string;
  timestamp: number;
  runtime: {
    phpVersion: string;
    mysqliLoaded: boolean;
    pdoMysqlLoaded: boolean;
    socketsLoaded: boolean;
  };
}

export interface ConfigIndexPayload {
  domains: Record<string, { availableCfgs: number[]; url: string }>;
  specialEndpoints: Record<string, string>;
}

export interface SystemMetaPayload {
  cfg: number;
  gameVersion: string;
  gametitle?: string;
  iconlimit?: number;
  roomModes: Record<string, string>;
  gstate: Record<string, string>;
  gwin?: Record<string, string>;
  sexinfo: Record<string, string>;
  clubinfo: Record<string, string>;
  weatherinfo: Record<string, string>;
  typeinfo: Record<string, string>;
  iteminfo: Record<string, string>;
  itemspkinfo: Record<string, string>;
  infinfo: Record<string, string>;
  poseinfo: Record<string, string>;
  tacinfo: Record<string, string>;
  posetips?: Record<string, string>;
  tactips?: Record<string, string>;
  horizoninfo: Record<string, string>;
  apose?: number[];
  atac?: number[];
  shops?: number[];
  hospitals?: number[];
  depots?: number[];
  plsinfo: Record<string, string>;
  hplsinfo: Record<string, Record<string, string>>;
}

export type MapDropTuple = [
  area: number | string,
  count: number | string,
  name: string,
  kind: string,
  eff: number | string,
  sta: number | string,
  sk: string
];

export interface MapBranch {
  plsinfo?: string;
  xyinfo?: string;
  areainfo?: string;
  bg?: string;
  events?: string[];
  isindoor?: string;
  flags?: string[];
  tag?: string;
  item?: MapDropTuple[];
  npc?: number[] | Record<string, number>;
}

export interface MapDefinition {
  mid: number;
  branches: MapBranch[];
}

export interface GameMapsModeRule {
  entry: number;
  pick: Record<string, number>;
  exclude?: number[];
}

export interface AggregatedMapsPayload {
  cfg: number;
  findRateBase: number;
  plsFindModifier: Record<string, number>;
  shops: number[];
  hospitals: number[];
  depots: number[];
  gameMapsMode: GameMapsModeRule | null;
  eventNames: Record<string, string>;
  maps: Record<string, MapDefinition>;
}

export interface ItemTuple {
  itm: string;
  itmk: string;
  itme: number | string;
  itms: number | string;
  itmsk: string;
}

export interface MixRecipe {
  class: string;
  stuff: string[];
  result: ItemTuple;
  karma1?: number | string;
  karma2?: number | string;
}

export interface MixItemPayload {
  recipes: MixRecipe[];
}

export interface SynchroRecipe {
  result: ItemTuple;
  star: number;
  req_tuner: string;
  req_materials: string[];
}

export interface OverlayRecipe {
  result: ItemTuple;
  star: number;
  material_count: number;
}

export interface WeaponChangeRule {
  from: string;
  to: string;
  itmk: string;
  itme: number | string;
  itms: number | string;
  itmsk: string;
}

export interface SpecialCraftPayload {
  synitem: SynchroRecipe[];
  overlay: OverlayRecipe[];
  wepchange: WeaponChangeRule[];
}

export interface ElementMixPayload {
  no_type_to_e_list?: number[];
  no_itm_to_e_list?: string[];
  no_itmk_to_e_list?: string[];
  no_itmsk_to_e_list?: string[];
  split_itm_fix?: Record<string, unknown>;
  [key: string]: unknown;
}

export interface SetItemsPayload {
  set_items_info: Record<string, { name: string; active: [number, number] }>;
  set_items: Record<string, Record<string, string>>;
}

export interface ShopCatalogEntry {
  kind: number;
  num: number;
  price: number;
  area: number;
  itm: string;
  itmk: string;
  itme: number | string;
  itms: number | string;
  itmsk: string;
}

export interface ShopCatalogPayload {
  items: ShopCatalogEntry[];
  [key: string]: unknown;
}

export interface NpcTemplate {
  source?: string;
  name: string;
  gd: 'm' | 'f' | string;
  icon: number;
  club: number;
  mhp: number;
  msp: number;
  att: number;
  def: number;
  lvl: number;
  money: number;
  pose: number;
  tactic: number;
  mode?: number;
  description?: string;
  wp: number;
  wk: number;
  wc: number;
  wg: number;
  wd: number;
  wf: number;
  wep: string;
  wepk: string;
  wepe: number;
  weps: number | string;
  wepsk: string;
  arb?: string;
  arbk?: string;
  arbe?: number;
  arbs?: number;
  arbsk?: string;
  arh?: string;
  arhe?: number;
  arhs?: number;
  arhsk?: string;
  ara?: string;
  arae?: number;
  aras?: number;
  arask?: string;
  arf?: string;
  arfe?: number;
  arfs?: number;
  arfsk?: string;
  art?: string;
  arte?: number;
  arts?: number | string;
  artsk?: string;
  clubskillpara?: Record<string, unknown>;
  [key: string]: unknown;
}

export interface NpcDictPayload {
  npcdict: Record<string, Record<string, NpcTemplate>>;
  npc_evolve?: Record<string, Record<string, string>>;
}

export interface CombatCfgPayload {
  counter_obbs: Record<string, number>;
  rangeinfo: Record<string, number>;
  hitrate_obbs: Record<string, number>;
  hitrate_max_obbs: Record<string, number>;
  hitrate_r: Record<string, number>;
  dmg_fluc: Record<string, number>;
  skill_dmg: Record<string, number>;
  def_kind: Record<string, string>;
  weather_attack_modifier: number[];
  weather_defend_modifier: number[];
  pose_attack_modifier?: number[];
  pose_defend_modifier?: number[];
  tactic_attack_modifier?: number[];
  tactic_defend_modifier?: number[];
  pls_attack_modifier?: number[];
  pls_defend_modifier?: number[];
  pls_find_modifier?: Record<string, number>;
  inf_att_p?: Record<string, number>;
  inf_def_p?: Record<string, number>;
  specialrate?: Record<string, number>;
  ex_attack?: string[];
  ex_def_kind?: Record<string, string>;
  ex_good_wep?: Record<string, string>;
  ex_base_dmg?: Record<string, number>;
  ex_max_dmg?: Record<string, number>;
  ex_wep_dmg?: Record<string, number>;
  ex_skill_dmg?: Record<string, number>;
  ex_dmg_fluc?: Record<string, number>;
  ex_inf?: Record<string, string>;
  ex_inf_punish?: Record<string, number>;
  [key: string]: unknown;
}

export interface TitleDefinition {
  id: number | string;
  name: string;
  className: string;
  desc: string;
  valid: Record<string, unknown> | null;
}

export interface TitlesPayload {
  count: number;
  titles: TitleDefinition[];
}

export interface ClubSkillDefinition {
  id: string;
  name: string;
  tags: string[];
  desc: string;
  bdesc: string;
  maxlvl: number | null;
  cost: number | number[] | null;
  input: string | null;
  numInput: boolean;
  choice: unknown;
}

export interface ClubSkillsPayload {
  cfg: number;
  clubs: Record<string, string>;
  clubSkills: Record<string, string[]>;
  blacklist: Record<string, number[]>;
  whitelist: Record<string, unknown>;
  tags: Record<string, string>;
  skills: Record<string, ClubSkillDefinition>;
}

export interface VnMixPayload {
  cfg: number;
  count: number;
  recipes: Array<{
    name?: string;
    class: string;
    stuff: string[];
    result: unknown[];
  }>;
}

export interface PhpdtsV2Envelope {
  protocol: 'phpdts.v2';
  roomId: number;
  gameNum: number;
  gameState: number;
  timestamp: number;
  actorPid: number | null;
  events: Array<{ type: string; payload?: Record<string, unknown> }>;
  stateDelta: Record<string, unknown>;
  ui: Record<string, unknown>;
  viewModel?: Record<string, unknown>;
}

export interface NpcHelpSlot {
  slot: string;
  name: string;
  kind: string;
  kindLabel: string;
  e: number;
  s: string;
  sk: string;
  skLabel: string;
}

export interface NpcHelpEntry {
  name: string;
  typeId: number;
  typeLabel: string;
  source: string;
  mode: number;
  num: number;
  gdLabel: string;
  icon: string;
  iconImg: string;
  aiconImg: string;
  lvl: number;
  mhp: number;
  msp: number;
  att: number;
  def: number;
  money: number;
  clubLabel: string;
  plsLabel: string;
  poseLabel: string;
  poseTip: string;
  tacticLabel: string;
  tacticTip: string;
  skillLabel: string;
  description: string;
  equipment: Record<'wep' | 'arb' | 'arh' | 'ara' | 'arf' | 'art', NpcHelpSlot | null>;
  bag: NpcHelpSlot[];
}

export interface NpcHelpTypeBucket {
  typeId: number;
  typeLabel: string;
  source: string;
  npcs: NpcHelpEntry[];
}

export interface NpcHelpGroup {
  key: string;
  title: string;
  types: NpcHelpTypeBucket[];
}

export interface NpcHelpPayload {
  cfg: number;
  count: number;
  groups: NpcHelpGroup[];
}

export interface HelpIntroTocItem {
  id: string;
  title: string;
}

export interface HelpIntroPayload {
  cfg: number;
  toc: HelpIntroTocItem[];
  bodyHtml: string;
}

export interface SanitizedUser {
  uid: number;
  username: string;
  groupid: number;
  roomid: number;
  lastgame: number;
  credits: number;
  credits2: number;
  validgames: number;
  wingames: number;
  winrate: number;
  gender: 'm' | 'f' | string;
  icon: number;
  club: number;
  nick: string;
  nickLabel?: string;
  nicksrev: { nicks: Array<number | string>; [key: string]: unknown };
  achrev: Record<string, { l?: number; v?: number }>;
  motto: string;
  killmsg: string;
  lastword: string;
  u_templateid: number;
}

export interface AuthResponsePayload {
  authenticated?: boolean;
  token?: string;
  user: SanitizedUser | null;
}

export interface RoomSummary {
  id: number;
  modeId: number;
  modeLabel: string;
  gamestate: number;
  stateLabel: string;
  gamenum: number;
  owner: string;
  nums: number;
  validnum: number;
  alivenum: number;
  canJoin: boolean;
  canLeave: boolean;
  canClose: boolean;
}

export interface LobbyStatePayload {
  serverTime: number;
  currentRoomId: number;
  roomModeId?: number;
  roomModeLabel?: string;
  gametitle?: string;
  gamenum: number;
  gamestate: number;
  stateLabel: string;
  starttime: number;
  timing?: number;
  areatime?: number;
  areahour?: number;
  arealimit?: number;
  areaadd?: number;
  areanum?: number;
  areaesc?: number;
  areawarn?: number;
  hack?: boolean;
  validnum: number;
  alivenum: number;
  deathnum: number;
  hplayer?: string;
  hdamage?: number;
  winmode?: number;
  winmodeLabel?: string;
  winner?: string;
  gamblingon?: number;
  adminmsg?: string;
  systemmsg?: string;
  unreadMessages?: number;
  inActiveGame?: boolean;
  roomModes: Record<string, string>;
  maxRooms: number;
  canCreateRoom: boolean;
  rooms: RoomSummary[];
}

export interface NewsItem {
  nid: number;
  time: number;
  news: string;
  args: string[];
  text?: string;
  tone?: string;
}

export interface ChatEntry {
  cid: number;
  type: string;
  typeLabel?: string;
  time: number;
  clock?: string;
  send: string;
  recv: string;
  msg: string;
}

export interface NewsPayload {
  roomId: number;
  mode?: 'last' | 'all' | 'chat';
  count: number;
  game?: {
    gamestate: number;
    stateLabel: string;
    weather: number;
    weatherLabel: string;
    hack: boolean;
    areanum: number;
    areaadd: number;
    areatime: number;
    nextAreas: string[];
  };
  items: NewsItem[];
  chats?: ChatEntry[];
}

export interface AlivePlayerSummary {
  pid: number;
  name: string;
  gd: string;
  sNo: number;
  avatar: string;
  pls: number;
  plsName?: string;
  lvl: number;
  killnum: number;
  money: number;
  teamId: string;
  teamIcon?: number;
  teamIconImg?: string;
  nickId: string;
  nickLabel: string;
  winrate: number;
  apm: number;
  motto: string;
}

export interface AlivePayload {
  roomId: number;
  mode: 'last' | 'all';
  count: number;
  players: AlivePlayerSummary[];
}

export interface RankEntry {
  rank: number;
  uid: number;
  username: string;
  credits: number;
  credits2: number;
  validgames: number;
  wingames: number;
  winrate: number;
  avatar: string;
  nickId: string;
  nickLabel: string;
  motto: string;
}

export interface RankPayload {
  sort: 'credits' | 'credits2' | 'winrate';
  count: number;
  ranking: RankEntry[];
}

export interface WinnerReplayLink {
  label: string;
  href: string;
}

export interface WinnerRecord {
  gid: number;
  name: string;
  nick: string;
  nickLabel?: string;
  icon: number;
  gd: string;
  iconImg?: string;
  wep: string;
  wmode: number;
  wmodeLabel?: string;
  teamID: string;
  teamMate: string;
  teamMembers?: string[];
  isTeam?: boolean;
  teamIcon: number;
  getime: number;
  gstime?: number;
  gtime?: number;
  vnum?: number;
  date?: string;
  time?: string;
  startDate?: string;
  endDate?: string;
  durationLabel?: string;
  hasArchiveNews?: boolean;
  motto: string;
  hdp: string;
  hdmg: number;
  hkp: string;
  hkill: number;
  replays?: WinnerReplayLink[];
  [key: string]: unknown;
}

export interface WinnersPayload {
  total?: number;
  start?: number;
  limit?: number;
  count?: number;
  winners?: WinnerRecord[];
  winner?: WinnerRecord;
  gid?: number;
  lines?: Array<{ text: string; tone: string }>;
}

export interface LiveMapPlace {
  id: number;
  name: string;
  xy: string;
  status: 'safe' | 'next_forbidden' | 'forbidden';
  branch?: number;
}

export interface LiveMapStatusPayload {
  roomId: number;
  cfg: number;
  areanum: number;
  areaadd: number;
  hack: boolean;
  rotationActive?: boolean;
  activeMapCount?: number;
  rows: string[];
  cols: number[];
  places: LiveMapPlace[];
}

export interface AchievementItem {
  id: number;
  title: string;
  level: number;
  maxLevel: number;
  progress: number;
  status: 'done' | 'in_progress' | 'pending';
  statusLabel: string;
  progressText: string;
  rewardText: string;
  rewardTitle: string;
  description: string;
  iconImg: string;
}

export interface AchievementCategory {
  id: string;
  name: string;
  desc: string;
  items: AchievementItem[];
}

export interface AchievementsSummary {
  dailyCanRefresh: boolean;
  dailyResetAt: number;
  dailyIds: number[];
  normal: AchievementCategory[];
  diary: AchievementCategory[];
}

export interface UserProfilePayload {
  isSelf: boolean;
  profile: SanitizedUser;
  achievements?: AchievementsSummary;
}

export interface PrivateMessageItem {
  mid: number;
  timestamp: number;
  deletedAt: number | null;
  read: boolean;
  checked: boolean;
  sender: string;
  title: string;
  content: string;
  enclosure: string;
}

export interface MessagesPayload {
  box: 'inbox' | 'trash';
  unreadCount: number;
  credits2: number;
  recoverCostPerItem: number;
  messages: PrivateMessageItem[];
}

export interface GameEntryOption {
  id: number;
  title: string;
  desc?: string;
}

export interface GameEntryShowPayload {
  roomId: number;
  cfg: number;
  gamenum: number;
  gamestate: number;
  validnum: number;
  validlimit: number;
  alreadyInGame: boolean;
  canEnter: boolean;
  blockReason: string | null;
  name: string;
  gender: 'm' | 'f';
  icon: number;
  iconlimit: number;
  icons: number[];
  nick: number;
  nickList: GameEntryOption[];
  normalGiftList: GameEntryOption[];
  specialGiftList: GameEntryOption[];
  motto: string;
  killMessage: string;
  lastWord: string;
  gameUrl: string;
}

export interface GameEntryEnterPayload {
  page: 'validOver';
  roomId: number;
  nick: string;
  nickDesc: string;
  name: string;
  sub: string;
  avatar: string;
  nowHp: number;
  maxHp: number;
  nowMp: number;
  maxMp: number;
  attack: number;
  defense: number;
  club: number;
  gift: string;
  weapon: string;
  randomItem1: string;
  randomItem2: string;
  gameUrl: string;
}

export interface GameItemSlotVM {
  slot: string;
  itm: string;
  displayName: string;
  itmk: string;
  typeLabel: string;
  itme: number;
  itms: string | number;
  itmsk: string;
  skLabel: string;
  skTooltip?: string;
  canMerge?: boolean;
  mergeTargets?: string[];
}

export interface GameSkillVM {
  id: string;
  name: string;
  descPlain: string;
  unlocked: boolean;
  unlockDesc: string;
  unlockAction?: string | null;
  lvl?: number | null;
  maxlvl?: number | null;
  cost?: number | number[] | null;
  choice?: unknown[] | null;
  currentChoice?: string | null;
  choiceOptions?: Array<{ value: string; label: string }> | null;
  numInput: boolean;
  action: string;
  isEmptySlot?: boolean;
  isC37?: boolean;
}

export interface GameMercenaryVM {
  mkey: string | number;
  pid: number;
  name: string;
  icon: string;
  hp: number;
  mhp: number;
  hpState: string;
  friendship: string;
  pls: number;
  plsName: string;
  canCover: boolean;
  paid: number;
  movePaid: number;
  atkPaid: number;
  nextPaid: number;
  canChase: boolean;
  leaveDesc: string;
}

export interface GameWorldViewModel {
  roomId: number;
  gamecfg: number;
  gamenum: number;
  gamestate: number;
  timestamp: number;
  starttime: number;
  areanum: number;
  areaadd: number;
  areatime: number;
  arealist: number[];
  weather: number;
  hack: boolean;
  alivenum: number;
  validnum: number;
  deathnum: number;
  winmode: number;
  winner: string;
  plsInfo: {
    id: number;
    name: string;
    groupId: number;
    bgPls: number;
    branch?: number;
    xy?: string;
    isForbidden: boolean;
    isNextForbidden: boolean;
    flags: string[];
    places: Record<string, string>;
    branches?: Record<string, number>;
  };
  noise: {
    time: number;
    secAgo: number;
    pls: number;
    plsName: string;
    mode: string;
    modeLabel: string;
  } | null;
  bgm: Array<{ id?: number | string; name?: string; url?: string; [key: string]: unknown }> | null;
}

export interface GameActorViewModel {
  pid: number;
  name: string;
  type: number;
  nickId: number | string;
  nick: string;
  sex: string;
  gd: string;
  sNo: number;
  icon: number;
  avatar: string;
  clubId: number;
  clubName: string;
  clubAvailable: Array<{ id: number; name: string; group?: 'normal' | 'special' | string }> | null;
  teamId: string;
  horizon: number;
  horizonName: string;
  cmdnum: number;
  hp: number;
  mhp: number;
  sp: number;
  msp: number;
  ss: number;
  mss: number;
  rage: number;
  lvl: number;
  exp: number;
  upexp: number;
  att: string;
  def: string;
  attDetail: string;
  defDetail: string;
  baseAtt: number;
  baseDef: number;
  money: number;
  rp: number;
  killnum: number;
  state: number;
  action: string;
  bid: number;
  infSp?: number;
  shieldInfo?: string;
  pose: { id: number; name: string; tip: string; options: number[] };
  tactic: { id: number; name: string; tip: string; options: number[] };
  inf: string;
  infList: Array<{ code: string; label: string }>;
  proficiency: Record<'wp' | 'wk' | 'wg' | 'wc' | 'wd' | 'wf', number>;
  equipment: Record<'wep' | 'wep2' | 'arb' | 'arh' | 'ara' | 'arf' | 'art', GameItemSlotVM | null>;
  bag: Record<'itm0' | 'itm1' | 'itm2' | 'itm3' | 'itm4' | 'itm5' | 'itm6', GameItemSlotVM | null>;
  itemBag: {
    items: Record<string, { itm: string; itmk: string; itme: number; itms: string | number; itmsk: string }>;
    num: number;
    limit: number;
    isEquipped: boolean;
  };
  skillPoint: number;
  skills: GameSkillVM[];
  elements: { elements: Array<{ index: number; title: string; num: number }>; max: number } | null;
  smeo?: Array<{ idx: number | string; id: number; kind: string; name: string; pls: number; plsName: string }>;
  searchQueue?: { forward: string | null; backward: string | null } | null;
  club21?: { eggs: Array<{ slot: string; index: number; itm: string }>; consumedTraits: number } | null;
  club37?: { slots: Array<{ slotKey: string; empty: boolean; name: string }> } | null;
  mercenaries?: GameMercenaryVM[];
  clbparaFlags?: { console: boolean; randver: number[]; hasMerc: boolean; club20PocketLost?: boolean };
  death: {
    state: number;
    title: string;
    cause: string;
    timestamp: number;
    time: string;
    killerName: string | null;
  } | null;
}

export interface GameActionsViewModel {
  mode: string;
  hasPendingItem?: boolean;
  bagFull?: boolean;
  itemPrompt?: 'itemfind' | 'itemmerge0' | 'itemdrop0' | null;
  mixChoices?: { mixmask: number; options: Array<{ index: number; name: string }> } | null;
  canMoveTo: Array<{ id: number; name: string; xy: string; branch?: number; isNextForbidden: boolean }>;
  canShop: boolean;
  canRestHospital: boolean;
  canDepot: boolean;
  canSong: boolean;
  canElectric: boolean;
  canPoison: boolean;
  canCraft: boolean;
  canElementMix: boolean;
  canItemBag?: boolean;
  canConsole: boolean;
  team?: { inTeam: boolean; teamId: string; teamSp: number; teamJoinSp: number };
  attackTypes: Array<{ id: string; name: string }>;
  encounter: {
    kind: 'enemy' | 'corpse' | 'teammate' | 'neut' | 'result';
    isChase?: boolean;
    pid: number;
    name: string;
    type: number;
    typeLabel: string;
    lvl: number;
    avatar: string;
    hpState: string;
    spState: string;
    rageState: string;
    weapon: string;
    hurt: string;
    tacLabel?: string;
    poseLabel?: string;
    battleTurns?: number | null;
    battleTitle: string;
    canSwapWeapon?: boolean;
    battleSkills?: Array<{ id: string; cmd: string; name: string; disabled: boolean; descPlain: string }>;
    enemySkills?: string[];
    corpseItems: Array<GameItemSlotVM | { slot: 'money'; amount: number }>;
    corpseOptions?: {
      allowDestroy: boolean;
      club20Split: boolean;
      club20Zombie: boolean;
      canCstick: boolean;
      canPickpocket: boolean;
      canLootDepot: boolean;
    } | null;
  } | null;
  shopCategories?: Array<{ id: number; label: string }>;
  shopItems: Array<{
    sid?: number;
    kind?: number;
    num?: number;
    price?: number;
    area?: number;
    item?: string;
    itmk?: string;
    typeLabel?: string;
    itme?: number;
    itms?: string | number;
    skLabel?: string;
  }>;
  depot?: {
    items: Array<{ iid: number; itm: string; itmk: string; itme: number; itms: string | number; itmsk: string }>;
    maxNum: number;
    saveCost: number;
    loadCost: number;
    money: number;
  } | null;
  emixInfo?: { emax: number; elementsInfo: string[] } | null;
  radar: { headers: string[]; rows: string[][] } | null;
  consolePanel?: { api: number; apis: number; noButton: boolean; canSearch: boolean; weather: number } | null;
  itemAction?: { kind: 'poison' | 'nametag' | 'supernametag' | 'deathnote' | 'oneonone'; sourceSlot: number } | null;
}

export interface GameDialogueRun {
  text: string;
  className?: string;
  bold?: boolean;
  heroTitle?: boolean;
  ruby?: string;
}

export interface GameDialogueBlock {
  kind: 'line' | 'spacer' | 'image';
  runs?: GameDialogueRun[];
  src?: string;
  style?: string;
}

export interface GameUiHintsViewModel {
  mode: string;
  mainTemplate: string;
  timerMs: number | null;
  openDialog: string | null;
  dialogueId: string | null;
  dialogue?: {
    id: string;
    openDialog: string | null;
    pages: Array<{ index: number; lines: string[]; blocks?: GameDialogueBlock[]; icon: string | null }>;
  } | null;
  redirectUrl: string | null;
  bgPls: number;
  plsLabel: string;
  aliveNum: number;
  teamId: string;
  digest: string;
}

export interface GameViewModelPayload {
  world: GameWorldViewModel;
  actor: GameActorViewModel | null;
  actions: GameActionsViewModel;
  logs: string[];
  uiHints: GameUiHintsViewModel;
}

export interface GameSessionPayload {
  username: string;
  roomId: number;
  gamenum: number;
  gamestate: number;
  gamecfg: number;
  inGame: boolean;
  pid: number;
  teamId: string;
  hp: number;
  wsAlive: boolean;
  wsToken: string;
}

export interface GameChatMessage {
  cid: number;
  type: string;
  typeLabel: string;
  time: number;
  clock: string;
  send: string;
  recv: string;
  msg: string;
}

export interface GameChatPayload {
  roomId: number;
  lastcid: number;
  teamId: string;
  notice: string | null;
  chats: GameChatMessage[];
  emojis: string[];
}

export interface GameEndPayload {
  page: 'end';
  ended: boolean;
  gamestate: number;
  title: string;
  deadInfo: {
    avatar: string;
    motto: string;
    info: string;
    time: string;
    killer: string | null;
  } | null;
  flag: {
    number: number;
    killNum: number;
    winner: string;
    winmode: number;
    winmodeLabel: string;
    state: number;
  };
}
