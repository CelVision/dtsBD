<template>
  <aside
    v-if="open"
    data-ui-panel="true"
    class="dts-panel fixed top-0 right-0 bottom-0 w-[640px] max-w-[56vw] z-30 flex flex-col border-l border-[#5b657d] bg-[#10131a]/95 text-[13px]"
  >
    <!-- Header + Tabs -->
    <div class="flex items-center justify-between px-3.5 py-2.5 border-b border-[#3b4252] bg-[#161b26]">
      <div class="flex items-center gap-3">
        <span class="font-bold text-base text-[#cceafa]">战术终端</span>
        <span class="text-sm text-amber-300 font-mono">￥{{ snap.self.money ?? 0 }}</span>
        <span class="text-sm text-[#98fb98] font-mono">技能点 {{ snap.self.skillPoints ?? 0 }}</span>
      </div>
      <button class="dts-btn text-xs" @click="$emit('close')">[M / Esc] 收起</button>
    </div>

    <div class="grid grid-cols-7 border-b border-[#3b4252] bg-[#131720] text-xs">
      <button
        v-for="t in tabs"
        :key="t.id"
        class="py-2.5 text-center border-r last:border-r-0 border-[#2c3342] hover:text-[#98fb98] cursor-pointer relative"
        :class="activeTab === t.id ? 'bg-[#1f2937] text-[#98fb98] font-bold border-b-2 border-b-[#98fb98]' : 'text-slate-300'"
        @click="$emit('update:activeTab', t.id)"
      >
        {{ t.label }}
        <span
          v-if="t.id === 'nearby' && nearbyCount > 0"
          class="inline-block px-1 min-w-4 text-[10px] rounded-xs bg-amber-400 text-black font-bold ml-1 align-middle"
        >{{ nearbyCount }}</span>
      </button>
    </div>

    <!-- Tab Body -->
    <div class="flex-1 overflow-y-auto p-3.5 space-y-3.5 text-[13px]">
      <!-- 1. 装备 / 状态 -->
      <template v-if="activeTab === 'equip'">
        <div class="grid grid-cols-2 gap-2.5 bg-[#0c0f15] p-3 border border-[#2c3342]">
          <div>基础+武器攻击: <b class="text-rose-300">{{ snap.self.att }}</b></div>
          <div>基础+防具防御: <b class="text-sky-300">{{ snap.self.def }}</b></div>
          <div class="col-span-2 flex flex-wrap gap-2.5 text-xs text-slate-300" v-if="snap.self.proficiencies">
            <span v-for="(val, key) in snap.self.proficiencies" :key="key">{{ key }}熟: <b class="text-white">{{ val }}</b></span>
          </div>
        </div>

        <div>
          <div class="font-bold text-[#cceafa] mb-1.5">已穿戴装备 (6 槽位)</div>
          <table class="dts-table w-full text-xs">
            <thead>
              <tr>
                <th class="b1 w-20 py-1">类别</th>
                <th class="b1 py-1 text-left">名称</th>
                <th class="b1 w-12 py-1">效果</th>
                <th class="b1 w-12 py-1">耐久</th>
                <th class="b1 w-28 py-1">词条</th>
                <th class="b1 w-20 py-1">操作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="eq in snap.self.equipment" :key="eq.slot">
                <td class="b2 py-1.5 px-1.5 whitespace-nowrap">
                  <span :class="eq.name ? 'text-slate-100' : 'text-slate-500'">{{ itemKindLabel(eq.kind, eq.slot) }}</span>
                </td>
                <td class="b3 py-1.5 px-2 text-left">
                  <div v-if="eq.name" class="flex items-center gap-1.5 flex-wrap">
                    <span class="font-bold text-slate-100">{{ eq.name }}</span>
                    <span
                      v-if="eq.slot === 'weapon' && !snap.self.weaponMatched"
                      class="px-1 py-0.2 text-[10px] bg-rose-950/90 text-amber-300 border border-amber-500/60"
                    >
                      非本系(需{{ snap.self.clubWeaponKey }})
                    </span>
                  </div>
                  <span v-else class="text-slate-500">无</span>
                </td>
                <td class="b3 py-1.5 px-1 text-center font-mono text-[#98fb98]">
                  {{ eq.name ? eq.effect : '-' }}
                </td>
                <td class="b3 py-1.5 px-1 text-center font-mono text-amber-200">
                  {{ eq.name ? formatDurability(eq.stack) : '-' }}
                </td>
                <td class="b3 py-1.5 px-1 text-center">
                  <div v-if="eq.flags?.length" class="flex flex-wrap justify-center gap-0.5">
                    <span
                      v-for="fl in formatItemFlags(eq.flags)"
                      :key="fl.code"
                      class="px-1 py-0.2 text-[10px] bg-[#1a2234] border border-[#475569] text-cyan-200"
                      :title="fl.code"
                    >{{ fl.label }}</span>
                  </div>
                  <span v-else class="text-slate-500">-</span>
                </td>
                <td class="b3 py-1.5 px-1 text-center whitespace-nowrap">
                  <button
                    v-if="eq.name && !(eq.slot === 'weapon' && eq.kind === 'WN')"
                    class="dts-btn !py-0.5 !px-2 text-xs text-amber-200"
                    @click="$emit('cmd', 'unequip_slot', { slot: eq.slot })"
                  >卸下</button>
                  <span v-else class="text-slate-600">-</span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <div>
          <div class="flex items-center justify-between mb-1.5">
            <span class="font-bold text-[#cceafa]">随身包裹 (固定 2~7 槽位)</span>
            <span class="text-[11px] text-slate-400">按住左侧 ⋮⋮ 可拖拽换位、或拖到地图丢弃</span>
          </div>
          <table class="dts-table w-full text-xs">
            <thead>
              <tr>
                <th class="b1 w-7 py-1">拖</th>
                <th class="b1 w-20 py-1">类别</th>
                <th class="b1 py-1 text-left">名称</th>
                <th class="b1 w-12 py-1">效果</th>
                <th class="b1 w-12 py-1">耐久</th>
                <th class="b1 w-24 py-1">词条</th>
                <th class="b1 w-24 py-1">操作</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="slotNum in [2, 3, 4, 5, 6, 7]"
                :key="'bag-' + slotNum"
                data-drop-zone="bag"
                :data-slot="slotNum"
                :class="bagRowHighlightClass(slotNum)"
              >
                <template v-if="bagItemAt(slotNum)">
                  <td
                    class="b2 p-0 w-7 text-center select-none cursor-grab active:cursor-grabbing text-slate-400 hover:text-[#98fb98] hover:bg-[#1e2636]"
                    title="按住拖动换位或拖出到地图丢弃"
                    @pointerdown="onDragBagRow($event, slotNum, bagItemAt(slotNum)!)"
                  >⋮⋮</td>
                  <td class="b2 py-1.5 px-1.5 whitespace-nowrap">
                    {{ itemKindLabel(bagItemAt(slotNum)!.kind) }}
                  </td>
                  <td class="b3 py-1.5 px-2 text-left">
                    <span class="text-slate-400 mr-1 font-mono">[{{ slotNum }}]</span>
                    <span class="font-bold text-slate-100">{{ bagItemAt(slotNum)!.name }}</span>
                  </td>
                  <td class="b3 py-1.5 px-1 text-center font-mono text-[#98fb98]">
                    {{ bagItemAt(slotNum)!.effect }}
                  </td>
                  <td class="b3 py-1.5 px-1 text-center font-mono text-amber-200">
                    {{ formatDurability(bagItemAt(slotNum)!.stack) }}
                  </td>
                  <td class="b3 py-1.5 px-1 text-center">
                    <div v-if="bagItemAt(slotNum)!.flags?.length" class="flex flex-wrap justify-center gap-0.5">
                      <span
                        v-for="fl in formatItemFlags(bagItemAt(slotNum)!.flags)"
                        :key="fl.code"
                        class="px-1 py-0.2 text-[10px] bg-[#1a2234] border border-[#475569] text-cyan-200"
                        :title="fl.code"
                      >{{ fl.label }}</span>
                    </div>
                    <span v-else class="text-slate-500">-</span>
                  </td>
                  <td class="b3 py-1.5 px-1 text-center whitespace-nowrap">
                    <div class="inline-flex items-center gap-1">
                      <button
                        v-if="bagItemAt(slotNum)!.isEquipment"
                        class="dts-btn !py-0.5 !px-1.5 text-xs"
                        @click="$emit('cmd', 'equip_slot', { slot: slotNum })"
                      >装备</button>
                      <button
                        v-else-if="bagItemAt(slotNum)!.isAmmo"
                        class="dts-btn !py-0.5 !px-1.5 text-xs text-amber-200"
                        @click="$emit('cmd', 'use_slot', { slot: slotNum })"
                      >装弹</button>
                      <button
                        v-else
                        class="dts-btn !py-0.5 !px-1.5 text-xs"
                        @click="$emit('cmd', 'use_slot', { slot: slotNum })"
                      >使用</button>
                      <button
                        class="dts-btn !py-0.5 !px-1.5 text-xs text-rose-300"
                        @click="$emit('cmd', 'drop_slot', { slot: slotNum })"
                      >丢弃</button>
                    </div>
                  </td>
                </template>
                <template v-else>
                  <td class="b2 p-0 w-7 text-center text-slate-600 select-none">·</td>
                  <td class="b2 py-1.5 px-1.5 text-slate-500">包裹{{ slotNum - 1 }}</td>
                  <td class="b3 py-1.5 px-2 text-left text-slate-500">[{{ slotNum }}] 空位（可拖入）</td>
                  <td class="b3 py-1.5 px-1 text-center text-slate-600">-</td>
                  <td class="b3 py-1.5 px-1 text-center text-slate-600">-</td>
                  <td class="b3 py-1.5 px-1 text-center text-slate-600">-</td>
                  <td class="b3 py-1.5 px-1 text-center text-slate-600">-</td>
                </template>
              </tr>
            </tbody>
          </table>
        </div>

        <div class="p-3 bg-[#0c0f15] border border-[#2c3342] space-y-2">
          <div class="font-bold text-[#cceafa]">部位致伤与异常状态清理</div>
          <div class="flex flex-wrap items-center gap-2">
            <span>负伤部位: <b class="text-rose-300">{{ formatInjuries(snap.self.injuries) || '无' }}</b></span>
            <button class="dts-btn" @click="$emit('cmd', 'heal_injury')">[消耗 50 体力包扎]</button>
          </div>
          <div class="flex flex-wrap items-center gap-2">
            <span>异常状态: <b class="text-purple-300">{{ formatAilments(snap.self.ailments) || '无' }}</b></span>
            <button class="dts-btn" @click="$emit('cmd', 'heal_ailment')">[消耗 200 体力净化]</button>
          </div>
        </div>
      </template>

      <!-- 2. 自动合成 (实时扫描 1~7) -->
      <template v-else-if="activeTab === 'craft'">
        <div class="flex items-center gap-2">
          <input
            v-model="craftQuery"
            type="text"
            placeholder="搜索配方产物或材料..."
            class="flex-1 bg-[#0b0e14] border border-[#3b4252] px-2.5 py-1.5 text-sm text-slate-100 outline-none focus:border-[#98fb98]"
          />
          <span class="text-slate-400">总 {{ recipes.length }} 条</span>
        </div>

        <div>
          <div class="font-bold text-[#98fb98] mb-1.5">当前可直接合成 ({{ readyRecipes.length }})</div>
          <div class="space-y-1.5">
            <div
              v-for="r in readyRecipes"
              :key="r.idx"
              class="flex items-center justify-between p-2.5 bg-[#12221a] border border-[#98fb98]/50"
            >
              <div class="min-w-0">
                <div class="font-bold text-[#98fb98]">{{ r.rec.result.name }} <span class="text-xs font-normal text-slate-300">({{ r.rec.result.kind }} 效{{ r.rec.result.effect }})</span></div>
                <div class="text-xs text-emerald-200">{{ r.rec.stuff.join(' + ') }}</div>
              </div>
              <button class="dts-btn active shrink-0" @click="$emit('cmd', 'craft', { recipeIdx: r.idx })">合成</button>
            </div>
            <div v-if="!readyRecipes.length" class="text-slate-500 py-1">当前背包暂无凑齐材料的配方（可在无月之影中心拾取 杂炊+松茸 或 咖喱+面包 测试）。</div>
          </div>
        </div>

        <div>
          <div class="font-bold text-slate-300 mb-1.5">已有部分材料的潜力配方 ({{ partialRecipes.length }})</div>
          <div class="space-y-1.5">
            <div
              v-for="r in partialRecipes.slice(0, 25)"
              :key="r.idx"
              class="p-2.5 bg-[#0e1118] border border-[#2c3342] opacity-80"
            >
              <div class="text-slate-200 font-bold">{{ r.rec.result.name }} <span class="font-normal text-slate-400">({{ r.rec.result.kind }})</span></div>
              <div class="flex flex-wrap gap-1 mt-1 text-xs">
                <span
                  v-for="(m, mi) in r.rec.stuff"
                  :key="mi"
                  class="px-1.5 py-0.5 border"
                  :class="bagNames.has(m) ? 'border-emerald-500/60 text-emerald-300 bg-emerald-950/40' : 'border-slate-700 text-slate-500'"
                >{{ m }}</span>
              </div>
            </div>
            <div v-if="!partialRecipes.length" class="text-slate-500 py-1">未匹配到部分材料配方。</div>
          </div>
        </div>
      </template>

      <!-- 3. 11图传送 (3s+1s) -->
      <template v-else-if="activeTab === 'teleport'">
        <div class="text-xs text-slate-300 bg-[#0c0f15] p-2.5 border border-[#2c3342]">
          快速模式已从全图池随机抽取 11 张图（固定无月之影+雏菊之丘+9图）。传送耗时 <b>3s + 1s</b>（前 1s 移动或受击打断）。
        </div>
        <div class="space-y-2">
          <div
            v-for="m in snap.maps"
            :key="m.id"
            class="flex items-center gap-3 p-2.5 border"
            :class="m.id === snap.mapId ? 'bg-[#13221c] border-[#98fb98]/70' : 'bg-[#0e1118] border-[#2c3342]'"
          >
            <img :src="`/img/location/${m.id}.jpg`" alt="loc" class="w-18 h-12 object-cover border border-[#495264] shrink-0" />
            <div class="flex-1 min-w-0">
              <div class="flex items-center gap-1.5">
                <span class="font-bold text-[#cceafa]">{{ m.name }}</span>
                <span v-if="m.tag" class="px-1 py-0.2 text-[11px] bg-slate-800 text-slate-300 border border-slate-600">{{ m.tag }}</span>
                <span v-if="m.isShop" class="px-1 py-0.2 text-[11px] bg-amber-950 text-amber-300 border border-amber-700">商店</span>
                <span v-if="m.restricted" class="px-1 py-0.2 text-[11px] bg-rose-950 text-rose-300 border border-rose-700">已禁区</span>
                <span v-else-if="m.nextRestricted" class="px-1 py-0.2 text-[11px] bg-amber-950/90 text-amber-300 border border-amber-500/70">即将禁区</span>
                <span v-else-if="m.isDeepZone" class="px-1 py-0.2 text-[11px] bg-slate-900 text-slate-400 border border-slate-700">深区</span>
              </div>
              <div class="text-xs text-slate-400 truncate">{{ m.description }}</div>
              <div class="text-xs text-slate-400 mt-0.5">NPC: {{ m.npcCount }} | 玩家: {{ m.playerCount }}</div>
            </div>
            <button
              v-if="m.id !== snap.mapId && !m.restricted"
              class="dts-btn shrink-0"
              @click="$emit('cmd', 'teleport', { mapId: m.id })"
            >传送</button>
            <span v-else-if="m.id === snap.mapId" class="text-[#98fb98] text-xs shrink-0 font-bold">当前所在</span>
          </div>
        </div>
      </template>

      <!-- 4. 技能树 -->
      <template v-else-if="activeTab === 'skills'">
        <div class="font-bold text-[#cceafa]">通用基础技能</div>
        <div class="space-y-2">
          <div v-for="u in universalSkills" :key="u.id" class="flex items-center justify-between p-2.5 bg-[#0e1118] border border-[#2c3342]">
            <div>
              <div class="font-bold text-slate-100">{{ u.name }} <span class="text-[#98fb98] font-mono">Lv.{{ snap.self.skillLevels?.[u.id] ?? 0 }}/{{ u.maxLevel }}</span></div>
              <div class="text-xs text-slate-400">{{ u.description }}</div>
            </div>
            <button class="dts-btn shrink-0" @click="$emit('cmd', 'upgrade_skill', { skillId: u.id })">+1 升级</button>
          </div>
        </div>

        <template v-if="currentClub">
          <div class="font-bold text-[#cceafa] pt-1">当前社团技能 ({{ currentClub.name }} · {{ currentClub.primaryWeaponKey }})</div>
          <div
            v-if="!snap.self.weaponMatched"
            class="p-2.5 bg-rose-950/60 border border-amber-500/60 text-xs text-amber-200 leading-relaxed"
          >
            当前装备「{{ snap.self.weaponName }}」({{ snap.self.weaponKey }}) 与社团「{{ currentClub.name }}」({{ currentClub.primaryWeaponKey }}系)不匹配：社团位移、主动特殊技能与被动效果已禁用，武器本身仍可正常攻击。
          </div>
          <div class="space-y-2">
            <div
              v-for="s in [currentClub.mobility, currentClub.passive, currentClub.active]"
              :key="s.id"
              class="flex items-center justify-between p-2.5 bg-[#0e1118] border border-[#2c3342]"
              :class="{ 'opacity-55 border-amber-700/40': !snap.self.weaponMatched }"
            >
              <div class="pr-2">
                <div class="font-bold text-amber-200">
                  {{ s.name }}
                  <span class="text-[#98fb98] font-mono">Lv.{{ snap.self.skillLevels?.[s.id] ?? 0 }}/5</span>
                  <span v-if="!snap.self.weaponMatched" class="ml-1.5 px-1 py-0.5 text-[11px] bg-rose-950 text-amber-300 border border-amber-600/60">已禁用</span>
                  <span v-if="s.id === 'wd_multi_mine'" class="text-xs text-lime-300 ml-1.5 font-mono">上限 {{ snap.self.maxMines }} 枚</span>
                </div>
                <div class="text-xs text-slate-400">{{ (s as any).description || '点选天赋提升本系专属位移距离/移速或缩减冷却' }}</div>
              </div>
              <button class="dts-btn shrink-0" @click="$emit('cmd', 'upgrade_skill', { skillId: s.id })">+1 升级</button>
            </div>
          </div>
        </template>
      </template>

      <!-- 5. 商店 (0.6s 读条购买) -->
      <template v-else-if="activeTab === 'shop'">
        <div class="p-2.5 border text-xs" :class="snap.self.inShopMap ? 'bg-[#12221a] border-[#98fb98]/50 text-[#98fb98]' : 'bg-rose-950/40 border-rose-700/60 text-rose-300'">
          {{ snap.self.inShopMap ? `当前区域已接入常磐补给商店｜持有金钱 ￥${snap.self.money ?? 0}（每次交易耗时 0.6s 短读条）` : '当前地图无商店！请先通过「11图传送」前往无月之影或商店标签地图。' }}
        </div>
        <div class="flex flex-wrap gap-1.5">
          <button
            v-for="cat in shop?.categories ?? []"
            :key="cat.kind"
            class="dts-btn !py-1 !px-2 text-xs"
            :class="{ active: shopCat === cat.kind }"
            @click="shopCat = cat.kind"
          >{{ cat.name }}</button>
        </div>
        <div class="space-y-1.5">
          <div
            v-for="entry in filteredShopItems"
            :key="entry.origIdx"
            class="flex items-center justify-between p-2.5 bg-[#0e1118] border border-[#2c3342]"
          >
            <div class="min-w-0">
              <div class="font-bold text-slate-100 flex items-center gap-1.5 flex-wrap">
                <span class="text-xs px-1 py-0.2 bg-[#14231b] border border-[#3b5244] text-[#98fb98] font-normal">{{ itemKindLabel(entry.it.item.kind) }}</span>
                <span>{{ entry.it.item.name }}</span>
                <span class="text-slate-300 font-normal text-xs font-mono">效{{ entry.it.item.effect }}/耐{{ formatDurability(entry.it.item.stack) }}</span>
                <span
                  v-for="fl in formatItemFlags(entry.it.item.flags)"
                  :key="'sf-' + fl.code"
                  class="px-1 py-0.2 text-[10px] bg-[#1a2234] border border-[#475569] text-cyan-200 font-normal"
                >{{ fl.label }}</span>
              </div>
              <div class="text-xs text-amber-300 font-mono">价格: ￥{{ entry.it.price }}</div>
            </div>
            <button
              class="dts-btn shrink-0"
              :disabled="!snap.self.inShopMap"
              @click="$emit('cmd', 'buy_item', { itemIdx: entry.origIdx })"
            >购买</button>
          </div>
        </div>
      </template>

      <!-- 6. 附近 (PUBG 风格：同时列出 2.5m 内所有宝箱、地面散落物品、与多具重叠尸体) -->
      <template v-else-if="activeTab === 'nearby'">
        <div class="text-xs text-slate-300 bg-[#0c0f15] p-2.5 border border-[#2c3342]">
          已列出周围 <b>2.5m</b> 内的全部可交互宝箱、地面物品与尸体（解决物体重叠难摸取）。支持点击直接拾取进空槽，或按住每行最左侧 <b>⋮⋮</b> 拖至左侧 [2~7] 背包槽精准替换。
        </div>

        <!-- Nearby Unopened Chests -->
        <div v-if="nearbyChests.length" class="space-y-1.5">
          <div class="font-bold text-amber-300 text-xs">附近未开启宝箱 ({{ nearbyChests.length }})</div>
          <div
            v-for="nc in nearbyChests"
            :key="'nch-' + nc.chest.id"
            class="flex items-center justify-between p-2.5 bg-[#1b170c] border border-amber-400/70"
          >
            <div>
              <div class="font-bold text-amber-200">补给宝箱 #{{ nc.chest.id }}</div>
              <div class="text-[11px] text-slate-400 font-mono">距离 {{ nc.dist.toFixed(1) }}m</div>
            </div>
            <button class="dts-btn active" @click="$emit('cmd', 'interact')">开启宝箱 (-10体力)</button>
          </div>
        </div>

        <!-- Nearby Ground Items -->
        <div class="space-y-1.5">
          <div class="font-bold text-[#98fb98] text-xs flex items-center justify-between">
            <span>附近地面物品 ({{ nearbyGroundItems.length }})</span>
            <span v-if="nearbyGroundItems.length" class="text-[11px] text-slate-400 font-normal">拖动 ⋮⋮ 可精准替换槽位</span>
          </div>
          <table v-if="nearbyGroundItems.length" class="dts-table w-full text-xs">
            <thead>
              <tr>
                <th class="b1 w-7 py-1">拖</th>
                <th class="b1 w-16 py-1">类别</th>
                <th class="b1 py-1 text-left">名称</th>
                <th class="b1 w-11 py-1">效/耐</th>
                <th class="b1 w-12 py-1">距离</th>
                <th class="b1 w-16 py-1">操作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="ng in nearbyGroundItems" :key="'ngi-' + ng.item.id">
                <td
                  class="b2 p-0 w-7 text-center select-none cursor-grab active:cursor-grabbing text-amber-300 hover:bg-[#2a2210]"
                  title="按住拖至左侧快捷栏 [2~7] 或背包槽位"
                  @pointerdown="onDragGround($event, ng.item)"
                >⋮⋮</td>
                <td class="b2 py-1 px-1 whitespace-nowrap">{{ itemKindLabel(ng.item.kind) }}</td>
                <td class="b3 py-1 px-2 text-left">
                  <div class="flex items-center gap-1 flex-wrap">
                    <span class="font-bold text-slate-100">{{ ng.item.name }}</span>
                    <span
                      v-for="fl in formatItemFlags(ng.item.flags)"
                      :key="'ngf-' + fl.code"
                      class="px-1 py-0.2 text-[10px] bg-[#1a2234] border border-[#475569] text-cyan-200"
                    >{{ fl.label }}</span>
                  </div>
                </td>
                <td class="b3 py-1 px-1 text-center font-mono text-amber-200 whitespace-nowrap">
                  {{ ng.item.effect }}/{{ formatDurability(ng.item.stack) }}
                </td>
                <td class="b3 py-1 px-1 text-center font-mono text-slate-300">{{ ng.dist.toFixed(1) }}m</td>
                <td class="b3 py-1 px-1 text-center">
                  <button
                    class="dts-btn !py-0.5 !px-2 text-xs"
                    @click="$emit('cmd', 'pickup_item', { itemId: ng.item.id, targetSlot: 0 })"
                  >拾取</button>
                </td>
              </tr>
            </tbody>
          </table>
          <div v-else class="text-slate-500 p-2.5 text-center border border-[#2c3342] bg-[#0c0f15] text-xs">
            周围 2.5m 内暂无地面散落物品
          </div>
        </div>

        <!-- ALL Nearby Corpses (overlapping corpses all visible simultaneously) -->
        <div class="space-y-2.5">
          <div class="font-bold text-rose-300 text-xs">附近全部尸体 ({{ nearbyCorpses.length }})</div>
          <div
            v-for="nc in nearbyCorpses"
            :key="'ncp-' + nc.corpse.id"
            class="p-3 bg-[#0e121a] border border-amber-400/55 space-y-2.5"
          >
            <div class="flex items-center gap-3 border-b border-[#2c3342] pb-2">
              <img
                :src="`/img/${nc.corpse.avatar}`"
                alt="corpse"
                class="w-12 h-12 object-cover border border-[#606c82] grayscale shrink-0"
              />
              <div class="flex-1 min-w-0">
                <div class="font-bold text-sm text-rose-300 truncate">{{ nc.corpse.name }} 的尸体</div>
                <div class="text-xs text-slate-400 font-mono">
                  距离 {{ nc.dist.toFixed(1) }}m · 保留 {{ nc.corpse.ttl.toFixed(0) }}s
                </div>
              </div>
              <button
                v-if="nc.corpse.money > 0"
                class="dts-btn active !py-1 !px-2.5 text-xs shrink-0"
                @click="$emit('cmd', 'loot_corpse', { corpseId: nc.corpse.id, itemIdx: -1, targetSlot: 0 })"
              >
                搜刮 ￥{{ nc.corpse.money }} (0.8s)
              </button>
            </div>

            <div class="space-y-1">
              <div
                v-for="ci in nc.corpse.items"
                :key="'nci-' + nc.corpse.id + '-' + ci.slot"
                class="flex items-stretch bg-[#11151f] border border-[#2c3342]"
              >
                <div
                  class="w-7 flex items-center justify-center border-r border-[#2c3342] bg-[#161b27] text-amber-300 cursor-grab active:cursor-grabbing select-none shrink-0 hover:bg-[#232b3d]"
                  title="按住拖至 [2~7] 指定槽位（0.8s 摸取并替换）"
                  @pointerdown="onDragCorpseItem($event, nc.corpse.id, ci)"
                >⋮⋮</div>
                <div class="flex-1 flex items-center justify-between gap-2 px-2.5 py-1.5 min-w-0">
                  <div class="min-w-0 flex items-center gap-1.5 flex-wrap">
                    <span class="text-xs px-1 py-0.2 bg-[#14231b] border border-[#3b5244] text-[#98fb98]">{{ itemKindLabel(ci.kind) }}</span>
                    <span class="font-bold text-slate-100">{{ ci.name }}</span>
                    <span class="text-xs text-slate-300 font-mono">效{{ ci.effect }}/耐{{ formatDurability(ci.stack) }}</span>
                    <span
                      v-for="fl in formatItemFlags(ci.flags)"
                      :key="'cf-' + fl.code"
                      class="px-1 py-0.2 text-[10px] bg-[#1a2234] border border-[#475569] text-cyan-200"
                    >{{ fl.label }}</span>
                  </div>
                  <button
                    class="dts-btn !py-0.5 !px-2 text-xs shrink-0"
                    @click="$emit('cmd', 'loot_corpse', { corpseId: nc.corpse.id, itemIdx: ci.slot, targetSlot: 0 })"
                  >
                    摸取 (0.8s)
                  </button>
                </div>
              </div>
              <div v-if="!nc.corpse.items?.length" class="text-slate-500 text-xs">遗物已全部搜空</div>
            </div>
          </div>
          <div v-if="!nearbyCorpses.length" class="text-slate-500 p-3 text-center border border-[#2c3342] bg-[#0c0f15] text-xs">
            当前 2.5m 范围内没有尸体
          </div>
        </div>
      </template>
      <!-- 7. 队伍 -->
      <template v-else-if="activeTab === 'team'">
        <div class="text-xs text-slate-300 bg-[#0c0f15] p-2.5 border border-[#2c3342]">
          组队后同队成员免疫彼此伤害（含近战/弹道/爆破），可在同图无视战争迷雾互见并在雷达标注位置。<b>2禁+（连斗）</b>后禁止新建或加入队伍。
        </div>

        <template v-if="snap.self.teamId">
          <div class="flex items-center justify-between p-3 bg-[#102029] border border-cyan-500/60">
            <div>
              <div class="text-xs text-cyan-300">当前所属队伍</div>
              <div class="text-base font-bold text-white">「{{ snap.self.teamId }}」</div>
            </div>
            <button class="dts-btn text-rose-300" @click="$emit('cmd', 'team_leave')">退出队伍</button>
          </div>

          <div class="space-y-2">
            <div class="font-bold text-[#cceafa]">队友状态 ({{ snap.teammates?.length ?? 0 }} 名队友在线)</div>
            <div
              v-for="tm in snap.teammates ?? []"
              :key="tm.id"
              class="flex items-center gap-3 p-2.5 bg-[#0e121a] border border-[#2c3342]"
            >
              <img :src="`/img/${tm.avatar}`" alt="mate" class="w-12 h-12 object-cover border border-cyan-500/50 shrink-0" />
              <div class="flex-1 min-w-0">
                <div class="flex justify-between items-center text-sm">
                  <span class="font-bold text-cyan-200 truncate">{{ tm.name }} <span class="text-xs text-slate-400">[{{ tm.weaponKey }}]</span></span>
                  <span class="text-xs text-amber-300 shrink-0">{{ tm.mapName }}</span>
                </div>
                <div class="w-full h-2 bg-[#080a0f] border border-[#3b4252] mt-1.5">
                  <div class="h-full bg-cyan-400" :style="{ width: `${Math.max(0, Math.min(100, (tm.hp / Math.max(1, tm.maxHp)) * 100))}%` }"></div>
                </div>
                <div class="text-xs text-slate-400 mt-1 font-mono">HP {{ tm.hp }}/{{ tm.maxHp }} · ({{ tm.x.toFixed(1) }}, {{ tm.y.toFixed(1) }})</div>
              </div>
            </div>
            <div v-if="!snap.teammates?.length" class="text-slate-500 p-3 text-center border border-[#2c3342] bg-[#0c0f15]">
              暂无其他队友在场，可在公频告知队伍名与密码邀请加入。
            </div>
          </div>
        </template>

        <template v-else>
          <div v-if="snap.matchPhase === 'combo' || snap.matchPhase === 'ended'" class="p-2.5 bg-rose-950/60 border border-rose-500/60 text-xs text-rose-200">
            当前已进入连斗/终局阶段，禁止创建或加入队伍。
          </div>
          <div class="grid grid-cols-1 gap-3">
            <div class="p-3 bg-[#0e121a] border border-[#2c3342] space-y-2">
              <div class="font-bold text-[#98fb98]">创建队伍（消耗 50 体力）</div>
              <div class="grid grid-cols-2 gap-2">
                <input v-model="teamCreateName" type="text" maxlength="20" placeholder="队伍名称" class="bg-[#080a0f] border border-[#3b4252] px-2.5 py-1.5 text-sm text-slate-100 outline-none focus:border-[#98fb98]" />
                <input v-model="teamCreatePass" type="text" maxlength="20" placeholder="队伍密码" class="bg-[#080a0f] border border-[#3b4252] px-2.5 py-1.5 text-sm text-slate-100 outline-none focus:border-[#98fb98]" />
              </div>
              <button
                class="dts-btn active w-full"
                :disabled="snap.matchPhase === 'combo' || snap.matchPhase === 'ended'"
                @click="submitCreateTeam"
              >创建队伍</button>
            </div>

            <div class="p-3 bg-[#0e121a] border border-[#2c3342] space-y-2">
              <div class="font-bold text-cyan-300">加入队伍（消耗 20 体力）</div>
              <div class="grid grid-cols-2 gap-2">
                <input v-model="teamJoinName" type="text" maxlength="20" placeholder="目标队伍名" class="bg-[#080a0f] border border-[#3b4252] px-2.5 py-1.5 text-sm text-slate-100 outline-none focus:border-cyan-400" />
                <input v-model="teamJoinPass" type="text" maxlength="20" placeholder="验证密码" class="bg-[#080a0f] border border-[#3b4252] px-2.5 py-1.5 text-sm text-slate-100 outline-none focus:border-cyan-400" />
              </div>
              <button
                class="dts-btn w-full"
                :disabled="snap.matchPhase === 'combo' || snap.matchPhase === 'ended'"
                @click="submitJoinTeam"
              >加入队伍</button>
            </div>
          </div>
        </template>
      </template>
    </div>
  </aside>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { dragState, startDragImmediate, torusDist, type DragSource, type DropTarget } from '../game/dragDrop';
import { formatDurability, formatItemFlags, itemKindLabel } from '../game/itemMeta';
import type { BagItemView, ChestView, ClubInfoSummary, CorpseView, GroundItemView, RecipeDef, ShopCatalog, WorldSnapshot } from '../game/types';

export type MenuTabId = 'equip' | 'craft' | 'teleport' | 'skills' | 'shop' | 'nearby' | 'team';

const props = defineProps<{
  open: boolean;
  activeTab: MenuTabId;
  snap: WorldSnapshot;
  clubs: ClubInfoSummary[];
  onDragCommit: (src: DragSource, target: DropTarget) => void;
}>();

const emit = defineEmits<{
  (e: 'close'): void;
  (e: 'update:activeTab', tab: MenuTabId): void;
  (e: 'cmd', type: string, payload?: unknown): void;
}>();

const tabs: Array<{ id: MenuTabId; label: string }> = [
  { id: 'equip', label: '装备状态' },
  { id: 'craft', label: '自动合成' },
  { id: 'teleport', label: '11图传送' },
  { id: 'skills', label: '技能树' },
  { id: 'shop', label: '商店' },
  { id: 'nearby', label: '附近' },
  { id: 'team', label: '队伍' },
];

const recipes = ref<RecipeDef[]>([]);
const shop = ref<ShopCatalog | null>(null);
const universalSkills = ref<Array<{ id: string; name: string; description: string; maxLevel: number }>>([]);
const craftQuery = ref('');
const shopCat = ref(1);
const teamCreateName = ref('');
const teamCreatePass = ref('');
const teamJoinName = ref('');
const teamJoinPass = ref('');

function submitCreateTeam(): void {
  if (!teamCreateName.value.trim() || !teamCreatePass.value.trim()) return;
  emit('cmd', 'team_create', { name: teamCreateName.value.trim(), password: teamCreatePass.value.trim() });
}

function submitJoinTeam(): void {
  if (!teamJoinName.value.trim() || !teamJoinPass.value.trim()) return;
  emit('cmd', 'team_join', { name: teamJoinName.value.trim(), password: teamJoinPass.value.trim() });
}

onMounted(async () => {
  try {
    const [rRes, sRes, cRes] = await Promise.all([
      fetch('/api/config/recipes'),
      fetch('/api/config/shops'),
      fetch('/api/config/clubs'),
    ]);
    if (rRes.ok) {
      const rJson = await rRes.json();
      recipes.value = rJson.recipes ?? [];
    }
    if (sRes.ok) {
      shop.value = await sRes.json();
      if (shop.value?.categories?.length) {
        shopCat.value = shop.value.categories[0].kind;
      }
    }
    if (cRes.ok) {
      const cJson = await cRes.json();
      universalSkills.value = cJson.universalSkills ?? [];
    }
  } catch {
    // Graceful silent fallback if offline
  }
});

const nearbyChests = computed<Array<{ chest: ChestView; dist: number }>>(() => {
  const sx = props.snap.self.x;
  const sy = props.snap.self.y;
  const out: Array<{ chest: ChestView; dist: number }> = [];
  for (const c of props.snap.chests ?? []) {
    if (c.opened) continue;
    const d = torusDist(sx, sy, c.x, c.y);
    if (d <= 2.35) out.push({ chest: c, dist: d });
  }
  out.sort((a, b) => a.dist - b.dist || a.chest.id - b.chest.id);
  return out;
});

const nearbyGroundItems = computed<Array<{ item: GroundItemView; dist: number }>>(() => {
  const sx = props.snap.self.x;
  const sy = props.snap.self.y;
  const out: Array<{ item: GroundItemView; dist: number }> = [];
  for (const gi of props.snap.items ?? []) {
    const d = torusDist(sx, sy, gi.x, gi.y);
    if (d <= 2.55) out.push({ item: gi, dist: d });
  }
  out.sort((a, b) => a.dist - b.dist || a.item.id - b.item.id);
  return out;
});

const nearbyCorpses = computed<Array<{ corpse: CorpseView; dist: number }>>(() => {
  const sx = props.snap.self.x;
  const sy = props.snap.self.y;
  const out: Array<{ corpse: CorpseView; dist: number }> = [];
  for (const cp of props.snap.corpses ?? []) {
    const d = torusDist(sx, sy, cp.x, cp.y);
    if (d <= 2.55) out.push({ corpse: cp, dist: d });
  }
  out.sort((a, b) => a.dist - b.dist || a.corpse.id - b.corpse.id);
  return out;
});

const nearbyCount = computed(() =>
  nearbyChests.value.length + nearbyGroundItems.value.length + nearbyCorpses.value.length,
);

function bagRowHighlightClass(slotNum: number): string {
  if (!dragState.active || dragState.target.kind !== 'bag' || dragState.target.slot !== slotNum) {
    return '';
  }
  const hasItem = Boolean(bagItemAt(slotNum));
  return hasItem ? 'outline-2 outline-amber-400 bg-amber-950/30' : 'outline-2 outline-[#98fb98] bg-emerald-950/30';
}

function onDragBagRow(ev: PointerEvent, slotNum: number, item: BagItemView): void {
  startDragImmediate(ev, { sourceKind: 'bag', fromSlot: slotNum, item: { ...item } }, props.onDragCommit);
}

function onDragGround(ev: PointerEvent, gi: GroundItemView): void {
  startDragImmediate(
    ev,
    {
      sourceKind: 'ground',
      itemId: gi.id,
      item: {
        name: gi.name,
        kind: gi.kind,
        effect: gi.effect,
        stack: gi.stack,
        flags: gi.flags,
        isEquipment: gi.kind.startsWith('W') || gi.kind.startsWith('D') || gi.kind === 'A',
      },
    },
    props.onDragCommit,
  );
}

function onDragCorpseItem(ev: PointerEvent, corpseId: number, ci: BagItemView): void {
  startDragImmediate(
    ev,
    {
      sourceKind: 'corpse',
      corpseId,
      corpseItemIdx: ci.slot,
      item: { ...ci },
    },
    props.onDragCommit,
  );
}

const bagNames = computed(() => new Set((props.snap.inventory ?? []).map((x) => x.name)));

const categorizedRecipes = computed(() => {
  const counts = new Map<string, number>();
  for (const it of props.snap.inventory ?? []) {
    counts.set(it.name, (counts.get(it.name) ?? 0) + 1);
  }
  const q = craftQuery.value.trim().toLowerCase();
  const ready: Array<{ idx: number; rec: RecipeDef }> = [];
  const partial: Array<{ idx: number; rec: RecipeDef }> = [];

  for (let i = 0; i < recipes.value.length; i++) {
    const rec = recipes.value[i];
    if (q && !rec.result.name.toLowerCase().includes(q) && !rec.stuff.some((s) => s.toLowerCase().includes(q))) {
      continue;
    }
    const rem = new Map(counts);
    let matched = 0;
    for (const s of rec.stuff) {
      const cur = rem.get(s) ?? 0;
      if (cur > 0) {
        rem.set(s, cur - 1);
        matched++;
      }
    }
    if (matched === rec.stuff.length) {
      ready.push({ idx: i, rec });
    } else if (matched > 0) {
      partial.push({ idx: i, rec });
    }
  }
  return { ready, partial };
});

const readyRecipes = computed(() => categorizedRecipes.value.ready);
const partialRecipes = computed(() => categorizedRecipes.value.partial);

const currentClub = computed(() => props.clubs.find((c) => c.id === props.snap.self.clubId) ?? null);

const filteredShopItems = computed(() => {
  const list = shop.value?.items ?? [];
  const out: Array<{ origIdx: number; it: ShopCatalog['items'][number] }> = [];
  for (let i = 0; i < list.length; i++) {
    if (list[i].kind === shopCat.value) {
      out.push({ origIdx: i, it: list[i] });
    }
  }
  return out;
});

function bagItemAt(slotNum: number): BagItemView | undefined {
  return props.snap.inventory?.find((x) => x.slot === slotNum);
}

function formatInjuries(s: string): string {
  const m: Record<string, string> = { h: '头', b: '胸', a: '腕', f: '足' };
  return (s || '').split('').map((c) => m[c] || c).join(' · ');
}

function formatAilments(s: string): string {
  const m: Record<string, string> = { p: '中毒', u: '烧伤', i: '冻结', e: '麻痹', w: '混乱' };
  return (s || '').split('').map((c) => m[c] || c).join(' · ');
}
</script>
