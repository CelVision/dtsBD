<template>
  <div class="relative w-full h-full overflow-hidden bg-[#05060a] text-[14px]">
    <!-- PixiJS 2D Torus Battlefield Canvas -->
    <div ref="canvasHost" class="absolute inset-0"></div>

    <!-- M2.4 Recoil Screen-Edge Vignette VFX (Red Spikes w/o 'H', Faint Red Glow w/ 'H') -->
    <div
      v-if="snap?.self.recoilFxKind && (snap.self.recoilFxLeft ?? 0) > 0"
      class="fixed inset-0 pointer-events-none z-20 transition-opacity duration-75"
      :class="snap.self.recoilFxKind === 'recoil_heavy' ? 'dts-recoil-heavy' : 'dts-recoil-light'"
      :style="{ opacity: Math.min(1, (snap.self.recoilFxLeft ?? 0) * 2.2) }"
    ></div>

    <!-- Hover Enemy Qualitative Intel Card -->
    <EnemyIntelCard :enemy="hoveredEnemy" :x="mouseX" :y="mouseY" />

    <!-- Auto-Reconnect Banner -->
    <div
      v-if="reconnecting || (!connected && snap)"
      class="dts-panel fixed top-16 left-1/2 -translate-x-1/2 px-5 py-2 rounded-sm z-40 border-amber-400 bg-amber-950/90 text-amber-200 text-sm font-bold"
    >
      {{ reconnecting
        ? `连接已断开，正在自动重连（第 ${reconnectAttempt} 次，角色保留 60 秒）...`
        : '网络连接已中断（若需重新加入可点击返回大厅）' }}
    </div>

    <!-- Match Ended Settlement Overlay -->
    <div
      v-if="snap?.matchPhase === 'ended'"
      data-ui-panel="true"
      class="fixed inset-0 z-50 bg-black/75 flex items-center justify-center p-4"
    >
      <div class="dts-panel max-w-md w-full p-6 border-rose-400/80 text-center space-y-4">
        <div class="text-2xl font-bold text-rose-300">本局强制结束</div>
        <div class="text-sm text-slate-200 leading-relaxed">{{ snap.endingReason || '全图 11 区均已封闭。' }}</div>
        <div class="grid grid-cols-2 gap-3 bg-[#0c0f15] p-3 border border-[#2c3342] text-sm">
          <div>总击杀: <b class="text-[#98fb98]">{{ snap.self.kills }}</b></div>
          <div>持有金钱: <b class="text-amber-300">￥{{ snap.self.money ?? 0 }}</b></div>
        </div>
        <div class="flex gap-2">
          <button
            v-if="isDemoRoom"
            class="dts-btn active flex-1 py-2 text-base font-bold"
            @click="sendCmd($event, 'respawn_bots')"
          >
            重新开局 (回到 0禁)
          </button>
          <button
            v-else
            class="dts-btn active flex-1 py-2 text-base font-bold"
            @click="onReEntry"
          >
            前往整备登记
          </button>
          <button class="dts-btn flex-1 py-2 text-base font-bold" @click="onLeaveRoom">
            返回大厅
          </button>
        </div>
      </div>
    </div>

    <!-- Player Elimination Overlay (Normal Quick Mode) -->
    <div
      v-else-if="snap && !snap.self.alive && !isDemoRoom"
      data-ui-panel="true"
      class="fixed inset-0 z-50 bg-black/75 flex items-center justify-center p-4"
    >
      <div class="dts-panel max-w-md w-full p-6 border-rose-500/80 text-center space-y-4">
        <div class="text-2xl font-bold text-rose-400">你在战场上阵亡了</div>
        <div class="text-sm text-slate-300">你的遗体与装备已留在了「{{ snap.mapName }}」战场中。</div>
        <div class="grid grid-cols-3 gap-2 bg-[#0c0f15] p-3 border border-[#2c3342] text-sm">
          <div>击杀: <b class="text-[#98fb98]">{{ snap.self.kills }}</b></div>
          <div>等级: <b class="text-sky-300">Lv.{{ snap.self.level }}</b></div>
          <div>金钱: <b class="text-amber-300">￥{{ snap.self.money ?? 0 }}</b></div>
        </div>
        <div class="flex gap-2">
          <button class="dts-btn active flex-1 py-2 text-base font-bold" @click="onReEntry">
            重新登记参战
          </button>
          <button class="dts-btn flex-1 py-2 text-base font-bold" @click="onLeaveRoom">
            返回大厅
          </button>
        </div>
      </div>
    </div>

    <!-- Center-Top: 3s+1s Teleport Progress OR Unified Supply/Loot/Shop Channel Bar -->
    <div
      v-if="snap?.self.teleportPhase"
      data-ui-panel="true"
      class="dts-panel fixed top-4 left-1/2 -translate-x-1/2 px-6 py-3 rounded-sm z-30 border-[#98fb98] text-center min-w-[300px]"
    >
      <div class="font-bold text-base text-[#98fb98]">
        {{ teleportPhaseLabel(snap.self.teleportPhase) }} -> {{ snap.self.teleportTarget }}
      </div>
      <div class="text-sm text-slate-300 font-mono mt-1">
        剩余 {{ (snap.self.teleportLeft ?? 0).toFixed(1) }}s {{ snap.self.teleportPhase === 'casting' ? '（移动或受击打断）' : '' }}
      </div>
    </div>

    <div
      v-else-if="snap?.self.channelKind"
      data-ui-panel="true"
      class="dts-panel fixed top-4 left-1/2 -translate-x-1/2 px-6 py-3 rounded-sm z-30 border-emerald-400 text-center min-w-[320px]"
    >
      <div class="flex justify-between items-center gap-4 text-sm font-bold text-emerald-300">
        <span>{{ snap.self.channelLabel }}</span>
        <span class="font-mono">{{ (snap.self.channelLeft ?? 0).toFixed(1) }}s</span>
      </div>
      <div class="w-full h-2.5 bg-[#0b0d12] border border-[#3b4252] mt-1.5">
        <div
          class="h-full bg-emerald-400 transition-all duration-75"
          :style="{ width: `${Math.round((snap.self.channelPct ?? 0) * 100)}%` }"
        ></div>
      </div>
      <div class="text-xs text-slate-400 mt-1">
        {{ snap.self.channelCanMove ? '可边移动边读条｜攻击 / 受击 将打断（或按 Esc 取消）' : '移动 / 攻击 / 受击 将打断读条（或按 Esc 取消）' }}
      </div>
    </div>

    <!-- Top-Left: Enlarged Legacy Portrait + Status Bars -->
    <div v-if="snap" data-ui-panel="true" class="dts-panel absolute top-3.5 left-3.5 p-3.5 flex gap-4 items-center rounded-sm min-w-[440px]">
      <div class="relative shrink-0 p-0.5 border border-[#606c82] bg-[#0b0d12] transition-all" :class="ailmentBorderClass">
        <img
          :src="`/img/${snap.self.avatar}`"
          alt="avatar"
          class="w-24 h-24 object-cover block bg-[#0b0d12]"
        />
        <span
          class="absolute bottom-0 right-0 px-2 py-0.5 text-xs bg-black/85 border-t border-l font-bold"
          :class="snap.self.weaponMatched ? 'text-[#98fb98] border-[#495264]' : 'text-amber-300 border-amber-500/80'"
        >
          {{ snap.self.weaponKey }}
        </span>
        <span class="absolute top-0 left-0 px-1.5 py-0.5 text-[11px] bg-black/80 text-sky-200 font-mono font-bold">
          Lv.{{ snap.self.level }}
        </span>
      </div>
      <div class="flex-1 min-w-0 space-y-1.5">
        <div class="flex items-center justify-between gap-2 text-[15px]">
          <div class="flex items-center gap-1.5 min-w-0">
            <span class="font-bold text-[#cceafa] truncate">{{ snap.self.name }} · {{ snap.self.clubName }}</span>
            <span
              v-if="snap.self.teamId"
              class="px-1.5 py-0.5 text-[11px] bg-cyan-950/90 text-cyan-300 border border-cyan-500/60 shrink-0 font-bold"
            >
              队:{{ snap.self.teamId }}
            </span>
            <span
              v-if="!snap.self.weaponMatched"
              class="px-1.5 py-0.5 text-[11px] bg-rose-950/90 text-amber-300 border border-amber-500/60 shrink-0 font-bold"
            >
              武器不匹配(需{{ snap.self.clubWeaponKey }})·社团技禁用
            </span>
          </div>
          <span class="text-xs text-[#98fb98] shrink-0 font-bold">击杀 {{ snap.self.kills }} | ￥{{ snap.self.money ?? 0 }}</span>
        </div>
        <div class="text-[13px] flex justify-between">
          <span>
            生命 {{ snap.self.hp }}/{{ snap.self.maxHp }}
            <span class="text-xs text-slate-400 ml-1">怒气 {{ snap.self.rage ?? 0 }} · EXP {{ snap.self.exp ?? 0 }}/{{ snap.self.expNext ?? 9 }}</span>
          </span>
          <span class="text-slate-300 font-mono">({{ snap.self.x.toFixed(1) }}, {{ snap.self.y.toFixed(1) }}) · {{ snap.self.speedMps.toFixed(1) }} m/s</span>
        </div>
        <div class="flex items-center flex-wrap gap-1.5 text-xs text-slate-300">
          <span class="px-1.5 py-0.2 bg-[#14231b] border border-[#3b5244] text-[#98fb98]">{{ itemKindLabel(snap.self.weaponKey) }}</span>
          <span class="font-bold text-slate-100">{{ snap.self.weaponName }}</span>
          <span class="font-mono text-[#98fb98]">效 {{ snap.self.weaponEffect ?? 0 }}</span>
          <span class="font-mono text-amber-200">耐 {{ formatDurability(snap.self.weaponStack ?? -1) }}</span>
          <span
            v-for="fl in formatItemFlags(snap.self.weaponFlags)"
            :key="'wf-' + fl.code"
            class="px-1 py-0.2 text-[10px] bg-[#1a2234] border border-[#475569] text-cyan-200"
          >{{ fl.label }}</span>
        </div>
        <div class="w-full h-3 bg-[#0b0d12] border border-[#3b4252] transition-all" :class="ailmentBorderClass">
          <div class="h-full bg-emerald-400 transition-all duration-75" :style="{ width: `${pct(snap.self.hp, snap.self.maxHp)}%` }"></div>
        </div>
        <div class="text-[13px] flex justify-between items-center gap-2">
          <span>体力 {{ snap.self.sp }}/{{ snap.self.maxSp }}</span>
          <div v-if="snap.self.weaponKey === 'WG' || snap.self.weaponKey === 'WJ'" class="flex items-center gap-1.5">
            <span class="font-bold" :class="snap.self.gunButtReady ? 'text-orange-300' : 'text-amber-300'">
              <template v-if="snap.self.reloadLeft > 0">换弹 {{ snap.self.reloadLeft.toFixed(1) }}s (-30%速)</template>
              <template v-else-if="snap.self.gunButtReady">空仓(枪托近战 {{ snap.self.magAmmo }}/{{ snap.self.magMax }})</template>
              <template v-else>弹匣 {{ snap.self.magAmmo }}/{{ snap.self.magMax }}</template>
            </span>
            <button v-if="snap.self.reloadLeft === 0 && snap.self.magAmmo < snap.self.magMax" class="dts-btn !py-0.5 !px-1.5 text-xs" @click="sendCmd($event, 'reload')">[R]换弹</button>
          </div>
          <span class="text-orange-300 font-bold" v-else-if="snap.self.aimingThrow">
            🎯 落点 {{ (snap.self.aimDistM ?? 0).toFixed(1) }}m（松手投掷）
          </span>
          <span class="text-lime-300 font-bold" v-else-if="snap.self.weaponKey === 'WD'">
            雷 {{ snap.self.armedMines + snap.self.pendingMines }}/{{ snap.self.maxMines }} ({{ snap.self.armedMines }}就绪)
          </span>
          <span class="text-orange-300 font-bold" v-else-if="snap.self.sprinting">
            ⚡ 疾跑加速中
          </span>
          <span class="text-lime-300 font-bold" v-if="snap.self.stealth">
            👁 潜行隐身中
          </span>
          <span class="text-yellow-300 font-bold" v-else-if="snap.self.superArmor">
            🛡 霸体中
          </span>
        </div>
        <div class="w-full h-2.5 bg-[#0b0d12] border border-[#3b4252]">
          <div class="h-full bg-sky-400 transition-all duration-75" :style="{ width: `${pct(snap.self.sp, snap.self.maxSp)}%` }"></div>
        </div>
        <div v-if="snap.self.injuries || snap.self.ailments" class="flex flex-wrap gap-1.5 text-[11px]">
          <span v-for="inj in (snap.self.injuries || '').split('')" :key="'i-'+inj" class="px-1.5 py-0.5 bg-amber-950/90 border border-amber-500/70 text-amber-200 font-bold">
            {{ injuryTagLabel(inj) }}
          </span>
          <span v-for="ail in (snap.self.ailments || '').split('')" :key="'a-'+ail" class="px-1.5 py-0.5 bg-purple-950/90 border border-fuchsia-500/70 text-fuchsia-200 font-bold">
            {{ ailmentTagLabel(ail) }}
          </span>
        </div>
        <div class="flex flex-wrap gap-2 pt-0.5 text-xs items-center">
          <button class="dts-btn !py-1 !px-2.5 text-xs" @click="sendCmd($event, 'stance_cycle')">
            [Ctrl] 姿态: <b class="text-[#98fb98]">{{ stanceLabel(snap.self.stance) }}</b>
          </button>
          <button class="dts-btn !py-1 !px-2.5 text-xs" :class="{ active: menuOpen }" @click="toggleMenu($event)">
            [Tab] 战术背包
          </button>
          <button
            v-if="(snap.self.skillPoints ?? 0) > 0"
            class="dts-btn active !py-1 !px-2 text-xs text-[#98fb98]"
            @click="openSkillsTab($event)"
          >
            ✦ 技能点 {{ snap.self.skillPoints }}
          </button>
          <button v-if="nearbyCount > 0" class="dts-btn active !py-1 !px-2.5 text-xs" @click="openNearbyTab($event)">
            [F] 附近 ({{ nearbyCount }})
          </button>
          <button class="dts-btn !py-1 !px-2.5 text-xs text-slate-200" @click="openSystemMenu($event)">
            ☰ 菜单 [Esc]
          </button>
          <span v-if="(snap.self.buffTimers?.c2_annihil ?? 0) > 0" class="px-2 py-0.5 bg-rose-950/90 border border-rose-500 text-rose-200 font-mono">
            歼灭 {{ snap.self.buffTimers?.c2_annihil?.toFixed(0) }}s
          </span>
          <span v-if="(snap.self.buffTimers?.c4_steady ?? 0) > 0" class="px-2 py-0.5 bg-emerald-950/90 border border-emerald-500 text-emerald-200 font-mono">
            静息 +{{ ((snap.self.buffTimers?.c4_steady ?? 0) * 100).toFixed(0) }}%
          </span>
          <span v-if="!snap.self.weaponMatched" class="px-2 py-1 bg-rose-950/70 border border-amber-500/50 text-amber-300">
            社团技禁用
          </span>
        </div>
      </div>
    </div>

    <!-- Left-Middle Vertical Hotbar (1: Equipped Weapon, 2~7: 6 Bag Slots + Yellow Ground Extension Slots) -->
    <div v-if="snap" data-ui-panel="true" class="dts-panel absolute left-3.5 top-1/2 -translate-y-1/2 p-2.5 flex flex-col gap-1.5 rounded-sm w-72">
      <div
        data-drop-zone="weapon"
        class="px-2.5 py-2 border flex justify-between items-center gap-2 text-[13px] transition-colors"
        :class="dragState.active && dragState.target.kind === 'weapon'
          ? 'border-[#98fb98] bg-[#1a3525] ring-1 ring-[#98fb98]'
          : 'border-[#98fb98]/75 bg-[#14231b]'"
      >
        <span class="text-[#98fb98] font-bold truncate">[1] {{ snap.self.weaponName }}</span>
        <span class="text-xs font-mono shrink-0 text-amber-200">
          效{{ snap.self.weaponEffect ?? 0 }}/耐{{ formatDurability(snap.self.weaponStack ?? -1) }}
        </span>
      </div>

      <div
        v-for="slotNum in [2, 3, 4, 5, 6, 7]"
        :key="slotNum"
        data-drop-zone="bag"
        :data-slot="slotNum"
        @pointerdown="onHotbarSlotPointerDown($event, slotNum)"
        class="border flex items-stretch gap-1 text-[13px] transition-colors"
        :class="hotbarSlotClass(slotNum)"
      >
        <div
          v-if="bagItemAt(slotNum)"
          class="w-5 flex items-center justify-center border-r border-[#2c3342] bg-[#0b0e16] text-slate-400 hover:text-[#98fb98] cursor-grab active:cursor-grabbing select-none shrink-0 text-[11px]"
          title="按住拖动到其它槽位、地图(丢弃)或右侧背包"
          @pointerdown="onHotbarHandlePointerDown($event, slotNum)"
        >⋮⋮</div>
        <div
          v-else
          class="w-5 flex items-center justify-center border-r border-[#232836] bg-[#090b10] text-slate-700 select-none shrink-0 text-[11px]"
        >·</div>

        <div class="flex-1 min-w-0 px-2 py-1.5 flex justify-between items-center gap-2 cursor-pointer">
          <template v-if="bagItemAt(slotNum)">
            <span class="truncate">[{{ slotNum }}] {{ bagItemAt(slotNum)!.name }}</span>
            <span v-if="bagItemAt(slotNum)!.isEquipment" class="text-xs text-amber-300 shrink-0 font-mono">
              效{{ bagItemAt(slotNum)!.effect }}/耐{{ formatDurability(bagItemAt(slotNum)!.stack) }}
            </span>
            <span v-else-if="bagItemAt(slotNum)!.isAmmo" class="text-xs text-amber-300 shrink-0 font-mono">
              装弹 ×{{ formatDurability(bagItemAt(slotNum)!.stack) }}
            </span>
            <span v-else class="text-xs text-emerald-300 shrink-0 font-mono">
              效{{ bagItemAt(slotNum)!.effect }} ×{{ formatDurability(bagItemAt(slotNum)!.stack) }}
            </span>
          </template>
          <template v-else>
            <span class="text-slate-500">[{{ slotNum }}] 空位</span>
          </template>
        </div>
      </div>

      <!-- Yellow-Bordered Temp Container & Ground Item Extension Slots -->
      <div v-if="nearbyQuickCount > 0" class="pt-1.5 mt-0.5 border-t border-amber-500/50 space-y-1">
        <div class="flex items-center justify-between px-0.5 text-[11px] text-amber-300 font-bold">
          <span>附近战利品 ({{ nearbyQuickCount }}) · 可拖入 2~7</span>
          <button
            class="text-[11px] text-[#cceafa] hover:text-[#98fb98] underline cursor-pointer"
            @click="openNearbyTab($event)"
          >附近全览</button>
        </div>

        <button
          v-if="nearbyUnopenedChest"
          class="w-full py-1 px-2 text-left text-[12px] border border-[#98fb98]/75 bg-[#11241a] hover:border-[#98fb98] text-[#98fb98] font-bold flex items-center justify-between cursor-pointer"
          @click="onQuickOpenChest($event)"
        >
          <span>[F] 开启{{ (nearbyUnopenedChest.tier || 'large') === 'large' ? '稀有宝箱' : '小型补给箱' }}</span>
          <span class="text-[11px] font-mono text-amber-200">
            {{ (nearbyUnopenedChest.tier || 'large') === 'large' ? '-10体力' : `${nearbyUnopenedChest.itemCount ?? 0}格` }}
          </span>
        </button>

        <div
          v-for="ci in nearbyOpenedChestItems.slice(0, 4)"
          :key="'ct-' + ci.chestId + '-' + ci.item.slot"
          class="border border-cyan-400/80 bg-[#0d1c22]/95 hover:border-cyan-200 text-cyan-100 flex items-stretch gap-1 text-[12px]"
        >
          <div
            class="w-5 flex items-center justify-center border-r border-cyan-500/40 bg-cyan-950/60 text-amber-300 hover:text-yellow-200 cursor-grab active:cursor-grabbing select-none shrink-0 text-[11px]"
            title="按住拖到上方 [2~7] 槽位精准放入或替换"
            @pointerdown="onChestHandlePointerDown($event, ci.chestId, ci.item)"
          >⋮⋮</div>
          <div
            class="flex-1 min-w-0 px-2 py-1 flex justify-between items-center gap-1.5 cursor-pointer"
            :title="bagHasEmptySlot ? '点击拿取放入空槽，或按住左侧 ⋮⋮ 拖入指定槽位' : '包裹已满：请按住左侧 ⋮⋮ 拖入 [2~7] 替换'"
            @click="onChestTempClick($event, ci.chestId, ci.item)"
          >
            <span class="truncate"><b class="text-cyan-300">[箱]</b> {{ ci.item.name }}</span>
            <span class="text-[11px] text-amber-200 font-mono shrink-0">
              效{{ ci.item.effect }}/{{ formatDurability(ci.item.stack) }}
            </span>
          </div>
        </div>

        <div
          v-for="ng in nearbyGroundItems.slice(0, Math.max(1, 5 - Math.min(4, nearbyOpenedChestItems.length)))"
          :key="'gt-' + ng.item.id"
          class="border border-amber-400/85 bg-[#231b0b]/95 hover:border-yellow-300 text-amber-100 flex items-stretch gap-1 text-[12px]"
        >
          <div
            class="w-5 flex items-center justify-center border-r border-amber-500/40 bg-amber-950/60 text-amber-300 hover:text-yellow-200 cursor-grab active:cursor-grabbing select-none shrink-0 text-[11px]"
            title="按住拖到上方 [2~7] 槽位精准放入或替换"
            @pointerdown="onGroundHandlePointerDown($event, ng.item)"
          >⋮⋮</div>
          <div
            class="flex-1 min-w-0 px-2 py-1 flex justify-between items-center gap-1.5 cursor-pointer"
            :title="bagHasEmptySlot ? '点击拾取放入空槽，或按住左侧 ⋮⋮ 拖入指定槽位' : '包裹已满：请按住左侧 ⋮⋮ 拖入 [2~7] 替换'"
            @click="onGroundTempClick($event, ng.item)"
          >
            <span class="truncate"><b class="text-amber-300">[地]</b> {{ ng.item.name }}</span>
            <span class="text-[11px] text-amber-200 font-mono shrink-0">
              效{{ ng.item.effect }}/{{ formatDurability(ng.item.stack) }}
            </span>
          </div>
        </div>
        <button
          v-if="nearbyOpenedChestItems.length + nearbyGroundItems.length > 5"
          class="w-full py-1 text-[11px] text-amber-200 bg-amber-950/40 border border-amber-500/50 hover:border-amber-300 cursor-pointer"
          @click="openNearbyTab($event)"
        >
          + 打开「附近」栏查看全部 ({{ nearbyOpenedChestItems.length + nearbyGroundItems.length }} 件)
        </button>
      </div>
    </div>

    <!-- Top-Right: Reused Location Thumbnail + 60m x 60m Radar + Key Zoom Controls -->
    <div
      v-if="snap"
      data-ui-panel="true"
      class="dts-panel absolute top-3.5 p-3.5 rounded-sm w-72 space-y-2.5 transition-all duration-150"
      :class="menuOpen ? 'right-[656px]' : 'right-3.5'"
    >
      <div class="flex items-center gap-3">
        <img :src="`/img/location/${snap.mapId}.jpg`" alt="map" class="w-16 h-11 object-cover border border-[#495264]" />
        <div class="min-w-0">
          <div class="text-[11px] text-slate-400 truncate">{{ activeRoomName || roomId }}</div>
          <div class="text-[#cceafa] font-bold text-[15px] truncate">{{ snap.mapName }}</div>
          <div class="text-xs text-amber-300 font-mono">
            {{ snap.restrictStage }}/{{ snap.maxRestrictStages }}禁 · {{ snap.weatherName }} · {{ snap.matchPhase === 'ended' ? '已结束' : `${Math.max(0, Math.ceil(snap.nextRestrictSec))}s` }}
          </div>
        </div>
      </div>
      <div class="relative w-full aspect-square bg-[#070a10] border border-[#3b4252] overflow-hidden">
        <div
          v-for="ch in snap.chests"
          :key="'rc' + ch.id"
          class="absolute -translate-x-1/2 -translate-y-1/2"
          :class="(ch.tier || 'large') === 'large'
            ? (ch.opened ? 'w-2 h-2 bg-slate-600' : 'w-2.5 h-2.5 bg-amber-400')
            : (ch.opened && (ch.itemCount ?? 0) === 0 ? 'w-1.5 h-1.5 bg-slate-700' : 'w-1.5 h-1.5 bg-cyan-300/85')"
          :style="{ left: `${(ch.x / MAP_SIZE) * 100}%`, top: `${(ch.y / MAP_SIZE) * 100}%` }"
        ></div>
        <div
          v-for="sp in snap.soundPings"
          :key="'sp' + sp.id"
          class="absolute w-4 h-4 -translate-x-1/2 -translate-y-1/2 rounded-full border border-rose-400 bg-rose-500/35 animate-ping"
          :style="{ left: `${(sp.x / MAP_SIZE) * 100}%`, top: `${(sp.y / MAP_SIZE) * 100}%` }"
        ></div>
        <div
          v-for="tm in sameMapTeammates"
          :key="'tm' + tm.id"
          class="absolute w-2.5 h-2.5 -translate-x-1/2 -translate-y-1/2 rounded-full bg-cyan-300 border border-black"
          :style="{ left: `${(tm.x / MAP_SIZE) * 100}%`, top: `${(tm.y / MAP_SIZE) * 100}%` }"
        ></div>
        <div
          v-for="rm in currentMapRadarMarkers"
          :key="'rd' + rm.id"
          class="absolute w-2.5 h-2.5 -translate-x-1/2 -translate-y-1/2 rounded-full border border-black animate-pulse"
          :class="rm.isBoss ? 'bg-rose-500' : rm.kind === 'player' ? 'bg-lime-300' : 'bg-amber-300'"
          :title="`${rm.name} (${rm.kind})`"
          :style="{ left: `${(rm.x / MAP_SIZE) * 100}%`, top: `${(rm.y / MAP_SIZE) * 100}%` }"
        ></div>
        <div
          class="absolute w-3 h-3 -translate-x-1/2 -translate-y-1/2 rounded-full bg-[#98fb98] border border-black"
          :style="{ left: `${(snap.self.x / MAP_SIZE) * 100}%`, top: `${(snap.self.y / MAP_SIZE) * 100}%` }"
        ></div>
      </div>
      <div class="text-xs text-slate-300 flex justify-between items-center">
        <span>画面缩放 [ - / + ]</span>
        <div class="flex items-center gap-1">
          <button class="dts-btn !py-0.5 !px-2 text-xs" @click="doZoom($event, -4)">-</button>
          <button class="dts-btn !py-0.5 !px-2 text-xs font-mono" @click="doZoomReset($event)">{{ zoomPct }}%</button>
          <button class="dts-btn !py-0.5 !px-2 text-xs" @click="doZoom($event, 4)">+</button>
        </div>
      </div>
      <div class="text-xs text-slate-400 flex justify-between gap-2">
        <span>RTT {{ rttMs > 0 ? `${rttMs}ms` : '--' }} · 回滚 {{ rollbackCount }}</span>
        <span :class="connected ? 'text-emerald-300' : 'text-amber-300'">{{ connected ? 'WS 在线' : '重连中' }}</span>
      </div>
    </div>

    <!-- Bottom-Left: Dev Sandbox Bar (Demo Mode Only; Hints moved to Esc System Menu) -->
    <div v-if="snap && isDemoRoom" data-ui-panel="true" class="dts-panel absolute bottom-3.5 left-3.5 p-2.5 rounded-sm space-y-1.5 max-w-[390px] xl:max-w-[440px]">
      <div class="flex flex-wrap items-center gap-2 text-[14px]">
        <span class="text-[#cceafa] font-bold mr-1">六系试验切换 (Demo):</span>
        <button
          v-for="c in clubs"
          :key="c.id"
          class="dts-btn !py-1 !px-3 text-[14px]"
          :class="{ active: snap.self.clubId === c.id }"
          @click="sendCmd($event, 'switch_club', { clubId: c.id })"
        >
          {{ c.primaryWeaponKey }}·{{ c.name }}
        </button>
      </div>
      <div class="flex flex-wrap items-center gap-2 text-[13px]">
        <button class="dts-btn !py-1 !px-2.5 text-[13px]" :class="{ active: snap.self.unbrokenTalent }" @click="sendCmd($event, 'toggle_talent')">
          投系天赋[疾跑不断流]: {{ snap.self.unbrokenTalent ? 'ON' : 'OFF' }}
        </button>
        <button class="dts-btn !py-1 !px-2.5 text-[13px]" @click="sendCmd($event, 'demo_inflict')">测试: 挂伤/异常</button>
        <button
          class="dts-btn !py-1 !px-2.5 text-[13px] text-amber-300"
          :disabled="snap.matchPhase === 'ended'"
          @click="sendCmd($event, 'advance_restrict')"
        >
          [推进禁区 {{ snap.restrictStage }}→{{ snap.restrictStage + 1 }}禁]
        </button>
        <button class="dts-btn !py-1 !px-2.5 text-[13px]" @click="sendCmd($event, 'respawn_bots')">重置至 0禁</button>
      </div>
    </div>

    <!-- Bottom-Center: Compact Club Skill Hotbar (Shift, RMB/K, Z / X / C, Switch Pill) -->
    <div
      v-if="snap && activeClub"
      data-ui-panel="true"
      class="dts-panel absolute bottom-3.5 left-1/2 -translate-x-1/2 z-20 px-2.5 py-2 rounded-sm flex items-center gap-1.5"
    >
      <!-- Shift Mobility Slot -->
      <div
        class="px-2 py-1 border text-center min-w-[68px]"
        :class="!snap.self.weaponMatched ? 'border-slate-700 bg-[#0b0e14] opacity-55' : snap.self.mobilityCd > 0 ? 'border-slate-600 bg-[#0d111a]' : 'border-[#3b5244] bg-[#101a15]'"
      >
        <div class="text-[10px] font-mono text-slate-400">Shift</div>
        <div class="text-xs font-bold text-slate-100 truncate max-w-[74px]">{{ activeClub.mobility.name }}</div>
        <div class="text-[10px] font-mono" :class="snap.self.mobilityCd > 0 ? 'text-amber-300' : 'text-[#98fb98]'">
          {{ snap.self.mobilityCd > 0 ? `${snap.self.mobilityCd.toFixed(1)}s` : '就绪' }}
        </div>
      </div>

      <!-- RMB/K Active Slot -->
      <div
        class="px-2 py-1 border text-center min-w-[68px]"
        :class="!snap.self.weaponMatched ? 'border-slate-700 bg-[#0b0e14] opacity-55' : snap.self.activeCd > 0 ? 'border-slate-600 bg-[#0d111a]' : 'border-[#3b5244] bg-[#101a15]'"
      >
        <div class="text-[10px] font-mono text-slate-400">右键 / K</div>
        <div class="text-xs font-bold text-slate-100 truncate max-w-[74px]">{{ activeClub.active.name }}</div>
        <div class="text-[10px] font-mono" :class="snap.self.activeCd > 0 ? 'text-amber-300' : 'text-[#98fb98]'">
          {{ snap.self.activeCd > 0 ? `${snap.self.activeCd.toFixed(1)}s` : '就绪' }}
        </div>
      </div>

      <div class="h-8 w-px bg-[#2c3342] mx-0.5"></div>

      <!-- Z / X / C Club Rage & Active Skill Slots -->
      <button
        v-for="item in hotbarTreeSlots"
        :key="item.key"
        class="px-2 py-1 border text-center min-w-[74px] cursor-pointer transition-colors"
        :class="skillBarSlotClass(item)"
        @click="handleHotbarClick($event, item)"
      >
        <div class="text-[10px] font-mono flex justify-between gap-1 text-slate-300">
          <span class="font-bold text-cyan-300">[{{ item.key }}]</span>
          <span v-if="item.skill?.rageCost" :class="(snap.self.rage ?? 0) >= item.skill.rageCost ? 'text-rose-300' : 'text-slate-500'">{{ item.skill.rageCost }}怒</span>
          <span v-else-if="item.skill?.maxUses" class="text-amber-300">{{ Math.max(0, item.skill.maxUses - (snap.self.skillUses?.[item.skill.id] ?? 0)) }}次</span>
        </div>
        <div class="text-xs font-bold truncate max-w-[82px]" :class="item.needsBranchChoice ? 'text-amber-300' : 'text-slate-100'">
          {{ item.needsBranchChoice ? '抉择路线' : (item.skill?.name ?? '--') }}
        </div>
        <div class="text-[10px] font-mono" :class="hotbarSubTextClass(item)">
          {{ hotbarSubText(item) }}
        </div>
      </button>

      <!-- Quick switch badge for c1_veteran / c3_offset / c5_focus when unlocked -->
      <button
        v-if="quickSwitchSkill"
        class="px-2 py-1 border border-cyan-700/70 bg-[#0e1726] hover:border-cyan-400 text-center cursor-pointer"
        @click="clickQuickSwitch($event, quickSwitchSkill.id)"
      >
        <div class="text-[10px] text-cyan-300 font-bold">{{ quickSwitchSkill.name }}</div>
        <div class="text-[11px] font-mono text-amber-200">{{ quickSwitchLabel(quickSwitchSkill.id) }}</div>
      </button>

      <!-- Equipped Song Card quick Sing button & Multi-mode weapon quick toggle -->
      <button
        v-if="equippedSongCardHud"
        class="px-2 py-1 border border-fuchsia-500/70 bg-[#1a1026] hover:border-fuchsia-300 text-center cursor-pointer"
        :disabled="(snap?.self.singCd ?? 0) > 0 || (snap?.self.ss ?? 0) < (equippedSongCardHud.effect || 1)"
        @click="clickSingHud($event)"
      >
        <div class="text-[10px] text-fuchsia-300 font-bold truncate max-w-[84px]">♪ {{ equippedSongCardHud.name }}</div>
        <div class="text-[11px] font-mono" :class="(snap?.self.singCd ?? 0) > 0 ? 'text-amber-300' : 'text-fuchsia-200'">
          {{ (snap?.self.singCd ?? 0) > 0 ? `${(snap?.self.singCd ?? 0).toFixed(1)}s` : `歌唱 -${equippedSongCardHud.effect}` }}
        </div>
      </button>
      <button
        v-if="snap?.self.weaponFlags?.includes('j')"
        class="px-2 py-1 border border-cyan-500/70 bg-[#0d1924] hover:border-cyan-300 text-center cursor-pointer"
        title="切换当前多重(j)武器形态"
        @click="clickWeaponSwapHud($event)"
      >
        <div class="text-[10px] text-cyan-300 font-bold">多重形态</div>
        <div class="text-[11px] font-mono text-amber-200">点击切换</div>
      </button>
      <button
        v-if="snap?.self.weaponKey === 'WD' || ((snap?.self.armedMines ?? 0) + (snap?.self.pendingMines ?? 0)) > 0"
        class="px-2 py-1 border border-orange-500/70 bg-[#1f130a] hover:border-orange-300 text-center cursor-pointer"
        title="按 E 或点击引爆已部署爆炸物"
        @click="sendCmd($event, 'detonate')"
      >
        <div class="text-[10px] text-orange-300 font-bold">[E] 引爆</div>
        <div class="text-[11px] font-mono text-amber-200">{{ snap?.self.armedMines ?? 0 }} 枚就绪</div>
      </button>
    </div>

    <!-- Bottom-Right: Personal Status Log ($log) + Global Battle Broadcasts + Public/Team Chat -->
    <div
      data-ui-panel="true"
      class="dts-panel absolute bottom-3.5 px-3.5 py-2.5 rounded-sm flex flex-col transition-all duration-150 w-[430px] 2xl:w-[520px]"
      :class="[logMinimized ? '' : 'h-80', menuOpen ? 'right-[656px]' : 'right-3.5']"
    >
      <div class="flex items-center justify-between gap-2 text-xs" :class="logMinimized ? '' : 'border-b border-[#3b4252] pb-2 mb-2'">
        <div class="flex items-center gap-1.5 min-w-0 flex-1">
          <button
            class="dts-btn !py-0.5 !px-2 text-xs shrink-0"
            :class="{ active: logTab === 'status' }"
            @click="switchLogTab($event, 'status')"
          >
            战场状况
            <span v-if="unreadStatus > 0" class="ml-1 px-1 bg-rose-600 text-white rounded-xs">{{ unreadStatus }}</span>
          </button>
          <button
            class="dts-btn !py-0.5 !px-2 text-xs shrink-0"
            :class="{ active: logTab === 'news' }"
            @click="switchLogTab($event, 'news')"
          >
            战况播报
            <span v-if="unreadNews > 0" class="ml-1 px-1 bg-amber-500 text-black font-bold rounded-xs">{{ unreadNews }}</span>
          </button>
          <button
            class="dts-btn !py-0.5 !px-2 text-xs shrink-0"
            :class="{ active: logTab === 'chat' }"
            @click="switchLogTab($event, 'chat')"
          >
            聊天频道
            <span v-if="unreadChat > 0" class="ml-1 px-1 bg-cyan-500 text-black font-bold rounded-xs">{{ unreadChat }}</span>
          </button>
          <span v-if="logMinimized" class="truncate text-[13px] ml-1" :class="visibleLogs.length ? logClass(visibleLogs[visibleLogs.length - 1].channel) : 'text-slate-400'">
            <template v-if="visibleLogs.length">
              [{{ visibleLogs[visibleLogs.length - 1].ts }}] {{ formatLogText(visibleLogs[visibleLogs.length - 1]) }}
            </template>
            <template v-else>暂无消息</template>
          </span>
        </div>
        <div class="flex items-center gap-2 shrink-0">
          <span class="text-slate-400 font-mono">Tick {{ snap?.tick ?? 0 }}</span>
          <button class="dts-btn !py-0.5 !px-2 text-xs" @click="toggleLogCollapse($event)">
            {{ logMinimized ? '展开' : '最小化' }}
          </button>
        </div>
      </div>

      <div v-if="!logMinimized" ref="logListRef" class="flex-1 overflow-y-auto space-y-1.5 text-[14px] leading-snug pr-1">
        <div v-for="(lg, idx) in visibleLogs" :key="idx" :class="logClass(lg.channel)">
          <span class="text-slate-500 mr-1.5 font-mono text-xs">[{{ lg.ts }}]</span>
          <template v-if="lg.channel === 'chat_public'">
            <span class="text-slate-400 mr-1">[公频]</span>
            <b class="text-white mr-1">{{ lg.sender }}:</b>
            <span>{{ lg.text }}</span>
          </template>
          <template v-else-if="lg.channel === 'chat_team'">
            <span class="text-cyan-400 mr-1">[队内·{{ lg.teamId }}]</span>
            <b class="text-cyan-200 mr-1">{{ lg.sender }}:</b>
            <span>{{ lg.text }}</span>
          </template>
          <template v-else>
            <span>{{ lg.text }}</span>
          </template>
        </div>
        <div v-if="!visibleLogs.length" class="text-slate-500 text-xs py-2">
          {{ emptyLogHint }}
        </div>
      </div>

      <div v-if="!logMinimized && logTab === 'chat'" class="flex items-center gap-1.5 pt-2 mt-1.5 border-t border-[#3b4252]">
        <select
          v-model="chatScope"
          class="bg-[#0b0e14] border border-[#3b4252] px-1.5 py-1 text-xs text-slate-200 outline-none focus:border-[#98fb98]"
        >
          <option value="public">公频</option>
          <option value="team" :disabled="!snap?.self.teamId">队内</option>
        </select>
        <input
          v-model="chatInput"
          type="text"
          maxlength="120"
          :placeholder="chatScope === 'team' ? '发送队内消息 (Enter)...' : '发送全服公频消息 (Enter)...'"
          class="flex-1 min-w-0 bg-[#0b0e14] border border-[#3b4252] px-2.5 py-1 text-xs text-slate-100 outline-none focus:border-[#98fb98]"
          @keydown.enter.prevent="submitChat"
        />
        <button class="dts-btn active !py-1 !px-2.5 text-xs shrink-0" @click="submitChat">发送</button>
      </div>
    </div>

    <!-- Right-Side Slide-Out Half-Screen Menu -->
    <RightMenu
      v-if="snap"
      :open="menuOpen"
      v-model:active-tab="menuTab"
      :snap="snap"
      :clubs="clubs"
      :on-drag-commit="handleDragCommit"
      @close="menuOpen = false"
      @cmd="sendMenuCmd"
      @use-slot="triggerBagSlotUse"
    />

    <!-- Target Bag Selection Modal (Poison, Blessing/Soul Gem, Rename Tag) -->
    <div
      v-if="pendingTargetItem"
      data-ui-panel="true"
      class="fixed inset-0 z-50 bg-black/65 flex items-center justify-center p-4"
      @click.self="pendingTargetItem = null"
    >
      <div class="dts-panel max-w-md w-full p-4 border-[#98fb98]/80 space-y-3">
        <div class="flex items-center justify-between border-b border-[#3b4252] pb-2">
          <div class="font-bold text-[#98fb98]">
            选择「{{ pendingTargetItem.source.name }}」的作用目标
          </div>
          <button class="dts-btn !py-0.5 !px-2 text-xs" @click="pendingTargetItem = null">取消</button>
        </div>

        <div v-if="pendingTargetItem.source.targetKind === 'rename_item'" class="space-y-1">
          <div class="text-xs text-slate-300">输入新的装备名称（最多 24 字）：</div>
          <input
            v-model="targetTextArg"
            type="text"
            maxlength="24"
            placeholder="例如：绝世好剑"
            class="w-full bg-[#090c12] border border-[#495264] px-2.5 py-1.5 text-sm text-white outline-none focus:border-[#98fb98]"
          />
        </div>

        <div class="space-y-1.5 max-h-60 overflow-y-auto">
          <div v-if="!eligibleTargetBagItems.length" class="text-xs text-rose-300 py-3 text-center">
            {{ pendingTargetItem.source.targetKind === 'gem_equip' ? '背包与已穿戴装备暂无带 [Z/菁英/可强化] 词条的装备。' : '背包 2~7 号位暂无符合条件的物品。' }}
          </div>
          <button
            v-for="cand in eligibleTargetBagItems"
            :key="'cand-' + cand.slot"
            class="dts-btn w-full flex items-center justify-between text-left px-3 py-2"
            @click="confirmTargetItemUse(cand.slot)"
          >
            <div>
              <span class="font-mono mr-1.5" :class="cand.slot < 0 ? 'text-cyan-300' : 'text-slate-400'">{{ cand.slotLabel || `[${cand.slot}]` }}</span>
              <span class="font-bold text-slate-100">{{ cand.name }}</span>
              <span class="text-xs text-cyan-300 ml-1.5">({{ cand.kind }})</span>
            </div>
            <span class="text-xs font-mono text-amber-200">
              效{{ cand.effect }} / 耐{{ formatDurability(cand.stack) }}
            </span>
          </button>
        </div>
      </div>
    </div>

    <!-- In-Game System Menu Overlay (Esc) -->
    <SystemMenuModal
      :open="systemMenuOpen"
      :room-name="activeRoomName || roomId"
      :player-name="snap?.self.name || playerName"
      :show-rings="showRings"
      :trap-detect-radius-m="snap?.self.trapDetectRadiusM"
      :zoom-pct="zoomPct"
      :audio-state="audioState"
      @close="systemMenuOpen = false"
      @detach-lobby="onDetachToLobby"
      @leave-room="onLeaveRoom"
      @open-tactical="openTacticalFromSystem"
      @toggle-rings="toggleRingsFromSystem"
      @reset-zoom="resetZoomFromSystem"
      @audio-toggle-play="audioMgr.togglePlay()"
      @audio-prev="audioMgr.prevTrack()"
      @audio-next="audioMgr.nextTrack()"
      @audio-volume="(p) => audioMgr.setVolumePct(p)"
      @audio-mute="audioMgr.toggleMute()"
      @audio-toggle-auto="audioMgr.setAutoEvent(!audioState.autoEvent)"
    />

    <!-- Floating Drag Ghost Card (Pointer-based Cross-Panel Dragging) -->
    <div
      v-if="dragState.active && dragState.source"
      class="fixed pointer-events-none z-50 px-2.5 py-1.5 border shadow-lg text-xs min-w-[170px] max-w-[260px]"
      :class="dragGhostBorderClass"
      :style="{ left: `${dragState.x + 14}px`, top: `${dragState.y + 14}px` }"
    >
      <div class="font-bold text-slate-100 truncate">
        <span class="text-[#98fb98] mr-1">[{{ itemKindLabel(dragState.source.item.kind) }}]</span>
        {{ dragState.source.item.name }}
      </div>
      <div class="text-[11px] font-mono text-amber-200 mt-0.5">
        效{{ dragState.source.item.effect }} / 耐{{ formatDurability(dragState.source.item.stack) }}
      </div>
      <div class="text-[11px] font-bold mt-1" :class="dragGhostHintClass">
        {{ dragGhostHintText }}
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref } from 'vue';
import EnemyIntelCard from './EnemyIntelCard.vue';
import RightMenu, { type MenuTabId } from './RightMenu.vue';
import SystemMenuModal from './SystemMenuModal.vue';
import {
  dragState,
  startDragImmediate,
  startDragWithThreshold,
  torusDist,
  type DragSource,
  type DropTarget,
} from '../game/dragDrop';
import {
  ACTION_ACTIVE,
  ACTION_ATTACK,
  ACTION_HOLD_ATTACK,
  ACTION_HOLD_MOBILITY,
  ACTION_MOBILITY_TAP,
  GameNetClient,
} from '../game/net';
import { ClientPredictor } from '../game/predictor';
import { ArenaRenderer, MAP_SIZE } from '../game/renderer';
import { GameAudioManager } from '../game/audio';
import { formatDurability, formatItemFlags, itemKindLabel } from '../game/itemMeta';
import type { ActorView, BagItemView, ChestView, ClubInfoSummary, ClubTreeSkill, GroundItemView, LogEntry, WorldSnapshot } from '../game/types';

const props = defineProps<{
  roomId: string;
  roomName: string;
  playerName: string;
  avatar: string;
  clubId: number;
  ticketId?: string;
  spawnMapId?: number;
  motto?: string;
  killMsg?: string;
  lastWord?: string;
  token?: string;
}>();

const emit = defineEmits<{
  (e: 'session-ready', payload: {
    roomId: string;
    roomName: string;
    sessionToken: string;
    playerName: string;
    avatar: string;
    clubId: number;
  }): void;
  (e: 'detach-lobby', payload: {
    roomId: string;
    roomName: string;
    sessionToken: string;
    playerName: string;
    avatar: string;
    clubId: number;
    mapName?: string;
  }): void;
  (e: 'exit-lobby'): void;
  (e: 're-entry'): void;
}>();

const canvasHost = ref<HTMLElement | null>(null);
const logListRef = ref<HTMLElement | null>(null);
const connected = ref(false);
const reconnecting = ref(false);
const reconnectAttempt = ref(0);
const rttMs = ref(0);
const rollbackCount = ref(0);
const activeRoomName = ref(props.roomName);
const roomMode = ref<'quick' | 'demo' | string>('quick');
const snap = ref<WorldSnapshot | null>(null);
const clubs = ref<ClubInfoSummary[]>([]);
const pendingTargetItem = ref<{ source: BagItemView } | null>(null);
const targetTextArg = ref('');
const statusLogs = ref<LogEntry[]>([]);
const newsLogs = ref<LogEntry[]>([]);
const chatLogs = ref<LogEntry[]>([]);
const logTab = ref<'status' | 'news' | 'chat'>('status');
const unreadStatus = ref(0);
const unreadNews = ref(0);
const unreadChat = ref(0);
const chatScope = ref<'public' | 'team'>('public');
const chatInput = ref('');
const showRings = ref(false);
const logMinimized = ref(false);
const zoomPct = ref(100);
const audioMgr = new GameAudioManager();
const audioState = audioMgr.state;

const systemMenuOpen = ref(false);
const menuOpen = ref(false);
const menuTab = ref<MenuTabId>('equip');
const hoveredEnemy = ref<ActorView | null>(null);
const mouseX = ref(0);
const mouseY = ref(0);

const visibleLogs = computed(() => {
  if (logTab.value === 'news') return newsLogs.value;
  if (logTab.value === 'chat') return chatLogs.value;
  return statusLogs.value;
});
const emptyLogHint = computed(() => {
  if (logTab.value === 'news') return '暂无全局战况播报（击杀、高伤、禁区推进与系统公告将在此显示）';
  if (logTab.value === 'chat') return '暂无聊天消息（可在下方输入公频或队内发言）';
  return '暂无个人行动日志（攻击、拾取、合成与受伤详情将在此显示）';
});
const sameMapTeammates = computed(() =>
  (snap.value?.teammates ?? []).filter((tm) => tm.mapId === snap.value?.mapId && tm.alive),
);
const isDemoRoom = computed(() => (snap.value?.roomMode || roomMode.value) === 'demo');
const currentMapRadarMarkers = computed(() =>
  (snap.value?.radarMarkers ?? []).filter((m) => m.mapId === snap.value?.mapId),
);
const EQUIP_SLOT_TARGET_MAP: Array<{ eqKey: string; targetSlot: number; label: string }> = [
  { eqKey: 'weapon', targetSlot: -1, label: '[已装备·武器]' },
  { eqKey: 'body', targetSlot: -2, label: '[已装备·身体]' },
  { eqKey: 'head', targetSlot: -3, label: '[已装备·头部]' },
  { eqKey: 'arm', targetSlot: -4, label: '[已装备·手臂]' },
  { eqKey: 'foot', targetSlot: -5, label: '[已装备·腿部]' },
  { eqKey: 'accessory', targetSlot: -6, label: '[已装备·饰物]' },
];

const eligibleTargetBagItems = computed(() => {
  const pend = pendingTargetItem.value;
  if (!pend) return [];
  const srcSlot = pend.source.slot;
  const kind = pend.source.targetKind;
  const out: Array<BagItemView & { slotLabel?: string }> = [];

  if (kind === 'gem_equip' || kind === 'rename_item') {
    for (const eqm of EQUIP_SLOT_TARGET_MAP) {
      const eq = snap.value?.self.equipment?.find((e) => e.slot === eqm.eqKey);
      if (!eq || !eq.name || (eqm.eqKey === 'weapon' && eq.kind === 'WN')) continue;
      if (kind === 'gem_equip' && (!eq.flags?.includes('Z') || eq.name.includes('宝石』'))) continue;
      out.push({
        slot: eqm.targetSlot,
        slotLabel: eqm.label,
        name: eq.name,
        kind: eq.kind,
        effect: eq.effect,
        stack: eq.stack,
        flags: eq.flags,
        isEquipment: true,
        isAmmo: false,
      });
    }
  }

  for (const it of snap.value?.inventory ?? []) {
    if (it.slot === srcSlot) continue;
    if (kind === 'food' && (it.kind.startsWith('H') || it.kind.startsWith('P'))) {
      out.push(it);
    } else if (kind === 'gem_equip' && Boolean(it.flags?.includes('Z')) && !it.name.includes('宝石』')) {
      out.push(it);
    } else if (kind === 'rename_item' && it.isEquipment) {
      out.push(it);
    }
  }
  return out;
});
const ailmentBorderClass = computed(() => {
  const ail = snap.value?.self.ailments ?? '';
  for (const ch of ['u', 'e', 'i', 'p', 'w']) {
    if (ail.includes(ch)) return `ail-${ch}`;
  }
  return '';
});

const nearbyUnopenedChest = computed<ChestView | null>(() => {
  const s = snap.value;
  if (!s) return null;
  let best: ChestView | null = null;
  let bestD = 2.65;
  for (const c of s.chests ?? []) {
    if (c.opened) continue;
    const d = torusDist(s.self.x, s.self.y, c.x, c.y);
    if (d <= bestD) {
      bestD = d;
      best = c;
    }
  }
  return best;
});

const nearbyUnopenedChestsCount = computed(() => {
  const s = snap.value;
  if (!s) return 0;
  let cnt = 0;
  for (const c of s.chests ?? []) {
    if (!c.opened && torusDist(s.self.x, s.self.y, c.x, c.y) <= 2.65) cnt++;
  }
  return cnt;
});

const nearbyOpenedChestItems = computed<Array<{ chestId: number; item: BagItemView }>>(() => {
  const s = snap.value;
  if (!s) return [];
  const chests = (s.chests ?? [])
    .filter((c) => c.opened && c.items && c.items.length > 0 && torusDist(s.self.x, s.self.y, c.x, c.y) <= 2.65)
    .sort((a, b) => torusDist(s.self.x, s.self.y, a.x, a.y) - torusDist(s.self.x, s.self.y, b.x, b.y));
  const out: Array<{ chestId: number; item: BagItemView }> = [];
  for (const ch of chests) {
    for (const it of ch.items ?? []) {
      out.push({ chestId: ch.id, item: it });
    }
  }
  return out;
});

const nearbyGroundItems = computed<Array<{ item: GroundItemView; dist: number }>>(() => {
  const s = snap.value;
  if (!s) return [];
  const out: Array<{ item: GroundItemView; dist: number }> = [];
  for (const gi of s.items ?? []) {
    const d = torusDist(s.self.x, s.self.y, gi.x, gi.y);
    if (d <= 2.55) out.push({ item: gi, dist: d });
  }
  out.sort((a, b) => a.dist - b.dist || a.item.id - b.item.id);
  return out;
});

const nearbyCorpsesCount = computed(() => {
  const s = snap.value;
  if (!s) return 0;
  let cnt = 0;
  for (const cp of s.corpses ?? []) {
    if (torusDist(s.self.x, s.self.y, cp.x, cp.y) <= 2.55) cnt++;
  }
  return cnt;
});

const nearbyQuickCount = computed(() =>
  (nearbyUnopenedChest.value ? 1 : 0) + nearbyOpenedChestItems.value.length + nearbyGroundItems.value.length,
);

const nearbyCount = computed(() =>
  nearbyUnopenedChestsCount.value +
  nearbyOpenedChestItems.value.length +
  nearbyGroundItems.value.length +
  nearbyCorpsesCount.value,
);

const bagHasEmptySlot = computed(() => {
  const occupied = new Set((snap.value?.inventory ?? []).map((x) => x.slot));
  return [2, 3, 4, 5, 6, 7].some((sl) => !occupied.has(sl));
});

const dragGhostHint = computed<{ text: string; textClass: string; borderClass: string }>(() => {
  const src = dragState.source;
  const tgt = dragState.target;
  if (!src) {
    return { text: '', textClass: 'text-slate-300', borderClass: 'border-slate-500 bg-[#10141c]/95' };
  }
  if (tgt.kind === 'weapon') {
    const isWep = src.item.kind.startsWith('W');
    return isWep
      ? { text: '松手直接装备为 [1] 主武器', textClass: 'text-[#98fb98]', borderClass: 'border-[#98fb98] bg-[#12261a]/95' }
      : { text: '非武器物品无法放入 [1] 槽位', textClass: 'text-rose-300', borderClass: 'border-rose-500 bg-[#251015]/95' };
  }
  if (tgt.kind === 'bag' && tgt.slot) {
    const targetOccupied = Boolean(bagItemAt(tgt.slot));
    if (src.sourceKind === 'bag') {
      if (src.fromSlot === tgt.slot) {
        return { text: '原槽位（拖到其它槽位可互换，拖到地图丢弃）', textClass: 'text-slate-300', borderClass: 'border-slate-400 bg-[#10141c]/95' };
      }
      return targetOccupied
        ? { text: `松手与 [${tgt.slot}] 互换位置`, textClass: 'text-cyan-200', borderClass: 'border-cyan-400 bg-[#10212b]/95' }
        : { text: `松手移入空槽 [${tgt.slot}]`, textClass: 'text-[#98fb98]', borderClass: 'border-[#98fb98] bg-[#12261a]/95' };
    }
    const prefix = src.sourceKind === 'corpse' ? '读条摸取并' : '松手';
    return targetOccupied
      ? { text: `${prefix}替换 [${tgt.slot}]（原物掉在脚边）`, textClass: 'text-amber-300', borderClass: 'border-amber-400 bg-[#261c0c]/95' }
      : { text: `${prefix}放入空槽 [${tgt.slot}]`, textClass: 'text-[#98fb98]', borderClass: 'border-[#98fb98] bg-[#12261a]/95' };
  }
  if (tgt.kind === 'map' && src.sourceKind === 'bag') {
    return { text: '松手丢弃至角色脚边地面', textClass: 'text-rose-300', borderClass: 'border-rose-400 bg-[#2b1015]/95' };
  }
  return {
    text: src.sourceKind === 'bag' ? '拖到地图空白处丢弃，或拖至目标槽位' : '拖至左侧/右侧 [2~7] 背包槽位放入或替换',
    textClass: 'text-slate-300',
    borderClass: 'border-amber-400/75 bg-[#151310]/95',
  };
});

const dragGhostHintText = computed(() => dragGhostHint.value.text);
const dragGhostHintClass = computed(() => dragGhostHint.value.textClass);
const dragGhostBorderClass = computed(() => dragGhostHint.value.borderClass);

const renderer = new ArenaRenderer();
const net = new GameNetClient();
const predictor = new ClientPredictor();

function clearHeldControls(): void {
  keys.clear();
  shiftHeld = false;
  lmbHeld = false;
  pendingAttack = false;
  pendingActive = false;
  pendingMobTap = false;
  ctrlTapPending = false;
}

function openSkillsTab(ev: Event): void {
  blurTarget(ev);
  menuTab.value = 'skills';
  menuOpen.value = true;
}

const activeClub = computed(() => {
  const s = snap.value;
  if (!s) return null;
  return clubs.value.find((c) => c.id === s.self.clubId) ?? null;
});

interface HotbarSlotItem {
  key: 'Z' | 'X' | 'C';
  skill: ClubTreeSkill | null;
  needsBranchChoice?: boolean;
}

const hotbarTreeSlots = computed<HotbarSlotItem[]>(() => {
  const s = snap.value;
  const club = activeClub.value;
  if (!s || !club?.skillTree?.length) return [];
  const out: HotbarSlotItem[] = [];
  for (const key of ['Z', 'X', 'C'] as const) {
    const cands = club.skillTree.filter((sk) => sk.slotKey === key);
    if (cands.length === 0) continue;
    if (cands.length === 1) {
      out.push({ key, skill: cands[0] });
    } else {
      // Mutually exclusive slot (e.g. Club 4 c4_roar vs c4_sniper)
      const chosen = cands.find((c) => s.self.skillChoices?.[`lock_${c.id}`] === '1');
      if (chosen) {
        out.push({ key, skill: chosen });
      } else {
        out.push({ key, skill: cands[0], needsBranchChoice: s.self.level >= (cands[0].unlockLevel ?? 0) });
      }
    }
  }
  return out;
});

const quickSwitchSkill = computed<ClubTreeSkill | null>(() => {
  const s = snap.value;
  const club = activeClub.value;
  if (!s || !club?.skillTree?.length) return null;
  const sw = club.skillTree.find((sk) => sk.kind === 'switch');
  if (!sw || s.self.level < (sw.unlockLevel ?? 0)) return null;
  return sw;
});

function quickSwitchLabel(skillId: string): string {
  const val = snap.value?.self.skillChoices?.[skillId];
  if (skillId === 'c3_offset') return val === 'off' ? '已关闭' : '已开启';
  if (skillId === 'c5_focus') return val === '1' ? '索敌+视野' : val === '2' ? '探物+寻宝' : '中立';
  return `防:${val || 'WD'}`;
}

const equippedSongCardHud = computed(() =>
  (snap.value?.self.equipment ?? []).find((e) => e.slot === 'accessory' && e.name && e.kind?.startsWith('ss')) ?? null,
);

function clickSingHud(ev: Event): void {
  blurTarget(ev);
  net.sendCommand('sing');
}

function clickWeaponSwapHud(ev: Event): void {
  blurTarget(ev);
  net.sendCommand('weapon_swap', { slot: 1 });
}

function clickQuickSwitch(ev: Event, skillId: string): void {
  blurTarget(ev);
  net.sendCommand('use_skill', { skillId });
}

function skillBarSlotClass(item: HotbarSlotItem): string {
  const s = snap.value;
  if (!s || !item.skill) return 'border-slate-700 bg-[#0b0e14] opacity-55';
  if (!s.self.weaponMatched) return 'border-slate-700 bg-[#0b0e14] opacity-55';
  if (s.self.armedSkillId === item.skill.id) return 'border-amber-400 bg-amber-950/65 ring-1 ring-amber-400';
  if (item.needsBranchChoice) return 'border-amber-500/80 bg-[#1a150b]';
  if ((item.skill.unlockLevel ?? 0) > s.self.level) return 'border-slate-700 bg-[#0b0e14] opacity-60';
  if ((s.self.skillCds?.[item.skill.id] ?? 0) > 0) return 'border-slate-600 bg-[#0d111a]';
  if (item.skill.kind === 'active' && (s.self.buffTimers?.[item.skill.id] ?? 0) > 0) return 'border-rose-400 bg-rose-950/55';
  return 'border-[#334155] bg-[#0f1622] hover:border-cyan-400';
}

function hotbarSubText(item: HotbarSlotItem): string {
  const s = snap.value;
  if (!s || !item.skill) return '--';
  if (item.needsBranchChoice) return '点此抉择';
  if ((item.skill.unlockLevel ?? 0) > s.self.level) return `Lv.${item.skill.unlockLevel}解锁`;
  if (s.self.armedSkillId === item.skill.id) return '下发触发!';
  const cd = s.self.skillCds?.[item.skill.id] ?? 0;
  if (cd > 0) return `${cd.toFixed(1)}s`;
  if (item.skill.maxUses && (s.self.skillUses?.[item.skill.id] ?? 0) >= item.skill.maxUses) return '已耗尽';
  if ((item.skill.rageCost ?? 0) > (s.self.rage ?? 0)) return '怒气不足';
  return '可释放';
}

function hotbarSubTextClass(item: HotbarSlotItem): string {
  const s = snap.value;
  if (!s || !item.skill) return 'text-slate-500';
  if (s.self.armedSkillId === item.skill.id) return 'text-amber-300 font-bold';
  if (item.needsBranchChoice) return 'text-amber-300';
  if ((item.skill.unlockLevel ?? 0) > s.self.level || (item.skill.rageCost ?? 0) > (s.self.rage ?? 0)) return 'text-slate-500';
  if ((s.self.skillCds?.[item.skill.id] ?? 0) > 0) return 'text-amber-300';
  return 'text-[#98fb98]';
}

function triggerSkillSlot(key: 'Z' | 'X' | 'C'): void {
  const item = hotbarTreeSlots.value.find((it) => it.key === key);
  if (!item || !item.skill) return;
  if (item.needsBranchChoice) {
    menuTab.value = 'skills';
    menuOpen.value = true;
    return;
  }
  net.sendCommand('use_skill', { skillId: item.skill.id });
}

function handleHotbarClick(ev: Event, item: HotbarSlotItem): void {
  blurTarget(ev);
  triggerSkillSlot(item.key);
}

function openSystemMenu(ev: Event): void {
  blurTarget(ev);
  systemMenuOpen.value = true;
  clearHeldControls();
}

function openTacticalFromSystem(): void {
  systemMenuOpen.value = false;
  menuOpen.value = true;
}

function toggleRingsFromSystem(): void {
  showRings.value = !showRings.value;
  renderer.showDebugRings = showRings.value;
}

function resetZoomFromSystem(): void {
  zoomPct.value = renderer.resetZoom();
}

function onDetachToLobby(): void {
  systemMenuOpen.value = false;
  const tok = net.getSessionToken();
  net.detachToLobby();
  emit('detach-lobby', {
    roomId: props.roomId,
    roomName: activeRoomName.value || props.roomName,
    sessionToken: tok,
    playerName: snap.value?.self.name || props.playerName,
    avatar: snap.value?.self.avatar || props.avatar,
    clubId: snap.value?.self.clubId || props.clubId,
    mapName: snap.value?.mapName,
  });
}

function onLeaveRoom(): void {
  systemMenuOpen.value = false;
  net.explicitLeave();
  emit('exit-lobby');
}

const keys = new Set<string>();
let shiftHeld = false;
let lmbHeld = false;
let aimYaw = 0;
let aimDistM = 6.5;
let pendingAttack = false;
let pendingActive = false;
let pendingMobTap = false;
let inputTimer: number | null = null;
let rafId: number | null = null;

function pct(cur: number, max: number): number {
  return Math.max(0, Math.min(100, (cur / Math.max(1, max)) * 100));
}

function stanceLabel(id: string): string {
  switch (id) {
    case 'loot': return '探物';
    case 'combat': return '战斗';
    case 'stealth_defend': return '偷袭+防御';
    case 'heal': return '治疗';
    default: return id;
  }
}

function injuryTagLabel(ch: string): string {
  switch (ch) {
    case 'h': return '伤:头部(命中↓)';
    case 'b': return '伤:胸部(防御↓)';
    case 'a': return '伤:腕部(攻击↓)';
    case 'f': return '伤:足部(移速↓)';
    default: return ch;
  }
}

function ailmentTagLabel(ch: string): string {
  switch (ch) {
    case 'p': return '异常:中毒';
    case 'u': return '异常:烧伤(攻↓)';
    case 'i': return '异常:冻结(速↓/防↓)';
    case 'e': return '异常:麻痹(命中↓)';
    case 'w': return '异常:混乱(防↓)';
    default: return ch;
  }
}

function teleportPhaseLabel(ph: string): string {
  switch (ph) {
    case 'casting': return '传送施法前摇 (0~1s)';
    case 'transition': return '跨图跃迁过渡 (1~2s)';
    case 'materializing': return '无敌实体化 (2~3s)';
    case 'ghost': return '落地虚化保护 (+1s)';
    default: return ph;
  }
}

function bagItemAt(slotNum: number): BagItemView | undefined {
  return snap.value?.inventory?.find((x) => x.slot === slotNum);
}

function hotbarSlotClass(slotNum: number): string {
  if (dragState.active && dragState.target.kind === 'bag' && dragState.target.slot === slotNum) {
    return bagItemAt(slotNum)
      ? '!border-amber-400 !bg-[#2b2010] ring-1 ring-amber-400 text-amber-100'
      : '!border-[#98fb98] !bg-[#163022] ring-1 ring-[#98fb98] text-[#98fb98]';
  }
  const it = bagItemAt(slotNum);
  if (it?.isEquipment) return 'border-[#334155] bg-[#14171f] text-slate-300 hover:border-amber-400';
  if (it?.isAmmo) return 'border-amber-600/70 bg-[#1a1811] text-amber-100 hover:border-amber-300';
  return 'border-[#3b4252] bg-[#11151f] text-slate-100 hover:border-[#98fb98]';
}

function handleDragCommit(src: DragSource, target: DropTarget): void {
  if (target.kind === 'weapon') {
    if (!src.item.kind.startsWith('W')) return;
    if (src.sourceKind === 'ground' && src.itemId) {
      net.sendCommand('pickup_item', { itemId: src.itemId, targetSlot: 1 });
    } else if (src.sourceKind === 'chest' && src.chestId != null && src.chestItemIdx != null) {
      net.sendCommand('loot_chest', { chestId: src.chestId, itemIdx: src.chestItemIdx, targetSlot: 1 });
    } else if (src.sourceKind === 'bag' && src.fromSlot) {
      net.sendCommand('equip_slot', { slot: src.fromSlot });
    }
    return;
  }

  if (target.kind === 'bag' && target.slot) {
    if (src.sourceKind === 'ground' && src.itemId) {
      net.sendCommand('pickup_item', { itemId: src.itemId, targetSlot: target.slot });
    } else if (src.sourceKind === 'chest' && src.chestId != null && src.chestItemIdx != null) {
      net.sendCommand('loot_chest', { chestId: src.chestId, itemIdx: src.chestItemIdx, targetSlot: target.slot });
    } else if (src.sourceKind === 'bag' && src.fromSlot && src.fromSlot !== target.slot) {
      net.sendCommand('swap_bag_slots', { fromSlot: src.fromSlot, toSlot: target.slot });
    } else if (src.sourceKind === 'corpse' && src.corpseId != null && src.corpseItemIdx != null) {
      net.sendCommand('loot_corpse', { corpseId: src.corpseId, itemIdx: src.corpseItemIdx, targetSlot: target.slot });
    }
    return;
  }

  if (target.kind === 'map' && src.sourceKind === 'bag' && src.fromSlot) {
    net.sendCommand('drop_slot', { slot: src.fromSlot });
  }
}

function onHotbarHandlePointerDown(ev: PointerEvent, slotNum: number): void {
  const it = bagItemAt(slotNum);
  if (!it) return;
  startDragImmediate(ev, { sourceKind: 'bag', fromSlot: slotNum, item: { ...it } }, handleDragCommit);
}

function onHotbarSlotPointerDown(ev: PointerEvent, slotNum: number): void {
  const it = bagItemAt(slotNum);
  if (!it) return;
  startDragWithThreshold(
    ev,
    { sourceKind: 'bag', fromSlot: slotNum, item: { ...it } },
    handleDragCommit,
    () => onBagSlotClick(ev, slotNum),
  );
}

function onGroundHandlePointerDown(ev: PointerEvent, gi: GroundItemView): void {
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
    handleDragCommit,
  );
}

function onGroundTempClick(ev: Event, gi: GroundItemView): void {
  blurTarget(ev);
  net.sendCommand('pickup_item', { itemId: gi.id, targetSlot: 0 });
}

function onChestHandlePointerDown(ev: PointerEvent, chestId: number, ci: BagItemView): void {
  startDragImmediate(
    ev,
    { sourceKind: 'chest', chestId, chestItemIdx: ci.slot, item: { ...ci } },
    handleDragCommit,
  );
}

function onChestTempClick(ev: Event, chestId: number, ci: BagItemView): void {
  blurTarget(ev);
  net.sendCommand('loot_chest', { chestId, itemIdx: ci.slot, targetSlot: 0 });
}

function onQuickOpenChest(ev: Event): void {
  blurTarget(ev);
  net.sendCommand('interact');
  menuTab.value = 'nearby';
  menuOpen.value = true;
}

function logClass(ch: string): string {
  if (ch === 'combat') return 'text-rose-300';
  if (ch === 'loot') return 'text-emerald-300';
  if (ch === 'broadcast') return 'text-amber-300 font-bold';
  if (ch === 'chat_team') return 'text-cyan-200';
  if (ch === 'chat_public') return 'text-slate-100';
  return 'text-sky-200';
}

function formatLogText(lg: LogEntry): string {
  if (lg.channel === 'chat_public' && lg.sender) return `[公频] ${lg.sender}: ${lg.text}`;
  if (lg.channel === 'chat_team' && lg.sender) return `[队内] ${lg.sender}: ${lg.text}`;
  return lg.text;
}

function switchLogTab(ev: Event, tab: 'status' | 'news' | 'chat'): void {
  blurTarget(ev);
  logTab.value = tab;
  if (tab === 'status') unreadStatus.value = 0;
  else if (tab === 'news') unreadNews.value = 0;
  else unreadChat.value = 0;
  if (!logMinimized.value) {
    nextTick(() => {
      if (logListRef.value) {
        logListRef.value.scrollTop = logListRef.value.scrollHeight;
      }
    });
  }
}

function submitChat(): void {
  const txt = chatInput.value.trim();
  if (!txt) return;
  const scope = chatScope.value === 'team' && snap.value?.self.teamId ? 'team' : 'public';
  net.sendCommand('chat', { scope, text: txt });
  chatInput.value = '';
}

function blurTarget(ev?: Event): void {
  const el = ev?.currentTarget as HTMLElement | undefined;
  el?.blur();
}

function sendCmd(ev: Event, type: string, payload?: unknown): void {
  blurTarget(ev);
  net.sendCommand(type, payload);
}

function sendMenuCmd(type: string, payload?: unknown): void {
  net.sendCommand(type, payload);
}

function toggleMenu(ev: Event): void {
  blurTarget(ev);
  menuOpen.value = !menuOpen.value;
}

function openNearbyTab(ev: Event): void {
  blurTarget(ev);
  menuTab.value = 'nearby';
  menuOpen.value = true;
}

function doZoom(ev: Event, delta: number): void {
  blurTarget(ev);
  zoomPct.value = renderer.zoomBy(delta);
}

function doZoomReset(ev: Event): void {
  blurTarget(ev);
  zoomPct.value = renderer.resetZoom();
}

function onBagSlotClick(ev: Event, slotNum: number): void {
  blurTarget(ev);
  const item = bagItemAt(slotNum);
  if (item?.isEquipment) {
    menuTab.value = 'equip';
    menuOpen.value = true;
    return;
  }
  triggerBagSlotUse(slotNum);
}

function triggerBagSlotUse(slotNum: number): void {
  const item = bagItemAt(slotNum);
  if (!item) return;
  if (item.needsTarget) {
    targetTextArg.value = '';
    pendingTargetItem.value = { source: item };
    return;
  }
  net.sendCommand('use_slot', { slot: slotNum });
}

function confirmTargetItemUse(targetSlot: number): void {
  const pend = pendingTargetItem.value;
  if (!pend) return;
  if (pend.source.targetKind === 'rename_item' && !targetTextArg.value.trim()) {
    return;
  }
  net.sendCommand('use_slot', {
    slot: pend.source.slot,
    targetSlot,
    textArg: targetTextArg.value.trim(),
  });
  pendingTargetItem.value = null;
  targetTextArg.value = '';
}

function onReEntry(): void {
  clearHeldControls();
  net.explicitLeave();
  emit('re-entry');
}

function handleInteractKey(): void {
  if (nearbyUnopenedChestsCount.value > 0) {
    net.sendCommand('interact');
    menuTab.value = 'nearby';
    menuOpen.value = true;
    return;
  }
  if (nearbyOpenedChestItems.value.length > 0 || nearbyCorpsesCount.value > 0 || nearbyGroundItems.value.length >= 2) {
    menuTab.value = 'nearby';
    menuOpen.value = true;
    return;
  }
  net.sendCommand('interact');
}

function toggleLogCollapse(ev: Event): void {
  blurTarget(ev);
  logMinimized.value = !logMinimized.value;
  if (!logMinimized.value) {
    nextTick(() => {
      if (logListRef.value) {
        logListRef.value.scrollTop = logListRef.value.scrollHeight;
      }
    });
  }
}

let ctrlTapPending = false;

function onKeyDown(e: KeyboardEvent): void {
  const tag = (e.target as HTMLElement)?.tagName;
  if (tag === 'INPUT' || tag === 'SELECT' || tag === 'TEXTAREA') {
    if (e.code === 'Escape') (e.target as HTMLElement).blur();
    return;
  }
  shiftHeld = e.shiftKey;
  const code = e.code;
  if (code !== 'ControlLeft' && code !== 'ControlRight') {
    ctrlTapPending = false;
  } else if (!e.repeat) {
    ctrlTapPending = true;
  }
  if (['Space', 'ShiftLeft', 'ShiftRight', 'Tab', 'ArrowUp', 'ArrowDown', 'ArrowLeft', 'ArrowRight'].includes(code)) {
    e.preventDefault();
  }
  if (!keys.has(code) && code === 'Escape') {
    if (snap.value?.self.channelKind) {
      net.sendCommand('cancel_channel');
    } else if (menuOpen.value) {
      menuOpen.value = false;
    } else {
      systemMenuOpen.value = !systemMenuOpen.value;
      if (systemMenuOpen.value) clearHeldControls();
    }
    keys.add(code);
    return;
  }
  if (systemMenuOpen.value) {
    return;
  }
  if (code === 'Equal' || code === 'NumpadAdd') {
    e.preventDefault();
    zoomPct.value = renderer.zoomBy(4);
  }
  if (code === 'Minus' || code === 'NumpadSubtract') {
    e.preventDefault();
    zoomPct.value = renderer.zoomBy(-4);
  }
  if (code === 'Digit0' || code === 'Numpad0') {
    zoomPct.value = renderer.resetZoom();
  }
  if (!keys.has(code)) {
    if (code === 'Tab' || code === 'KeyM') { menuOpen.value = !menuOpen.value; }
    if (code === 'ShiftLeft' || code === 'ShiftRight' || code === 'Space') pendingMobTap = true;
    if (code === 'KeyJ') {
      if (snap.value?.self.weaponKey !== 'WC') pendingAttack = true;
    }
    if (code === 'KeyK') pendingActive = true;
    if (code === 'KeyZ') triggerSkillSlot('Z');
    if (code === 'KeyX') triggerSkillSlot('X');
    if (code === 'KeyC') triggerSkillSlot('C');
    if (code === 'KeyR') net.sendCommand('reload');
    if (code === 'KeyF') handleInteractKey();
    if (code === 'KeyE') net.sendCommand('detonate');
    if (['Digit2', 'Digit3', 'Digit4', 'Digit5', 'Digit6', 'Digit7'].includes(code)) {
      triggerBagSlotUse(Number(code.replace('Digit', '')));
    }
  }
  keys.add(code);
}

function onKeyUp(e: KeyboardEvent): void {
  shiftHeld = e.shiftKey;
  if ((e.code === 'ControlLeft' || e.code === 'ControlRight') && ctrlTapPending && !systemMenuOpen.value) {
    net.sendCommand('stance_cycle');
  }
  if (e.code === 'ControlLeft' || e.code === 'ControlRight') {
    ctrlTapPending = false;
  }
  keys.delete(e.code);
}

function onWindowBlur(): void {
  clearHeldControls();
  hoveredEnemy.value = null;
}

function onMouseMove(e: MouseEvent): void {
  shiftHeld = e.shiftKey;
  mouseX.value = e.clientX;
  mouseY.value = e.clientY;
  aimYaw = renderer.getAimYawFromScreen(e.clientX, e.clientY);
  aimDistM = renderer.getAimDistMetersFromScreen(e.clientX, e.clientY);
  if (!systemMenuOpen.value && !dragState.active && (e.target as HTMLElement)?.tagName === 'CANVAS') {
    hoveredEnemy.value = renderer.hitTestEnemyAtScreen(e.clientX, e.clientY);
  } else {
    hoveredEnemy.value = null;
  }
}

function onMouseDown(e: MouseEvent): void {
  if (systemMenuOpen.value || dragState.active) return;
  if ((e.target as HTMLElement)?.tagName !== 'CANVAS') return;
  aimYaw = renderer.getAimYawFromScreen(e.clientX, e.clientY);
  aimDistM = renderer.getAimDistMetersFromScreen(e.clientX, e.clientY);
  if (e.button === 0) {
    lmbHeld = true;
    if (snap.value?.self.weaponKey !== 'WC') {
      pendingAttack = true;
    }
  }
  if (e.button === 2) pendingActive = true;
}

function onMouseUp(e: MouseEvent): void {
  if (e.button === 0) {
    lmbHeld = false;
  }
}

function onContextMenu(e: MouseEvent): void {
  if ((e.target as HTMLElement)?.tagName === 'CANVAS') e.preventDefault();
}

onMounted(async () => {
  renderer.showDebugRings = showRings.value;
  audioMgr.init();
  if (canvasHost.value) {
    await renderer.init(canvasHost.value);
  }

  window.addEventListener('keydown', onKeyDown);
  window.addEventListener('keyup', onKeyUp);
  window.addEventListener('blur', onWindowBlur);
  window.addEventListener('mousemove', onMouseMove);
  window.addEventListener('mousedown', onMouseDown);
  window.addEventListener('mouseup', onMouseUp);
  window.addEventListener('contextmenu', onContextMenu);

  net.connect(
    {
      roomId: props.roomId,
      token: props.token,
      name: props.playerName,
      club: props.clubId,
      avatar: props.avatar,
      ticketId: props.ticketId,
      spawnMapId: props.spawnMapId,
      motto: props.motto,
      killMsg: props.killMsg,
      lastWord: props.lastWord,
    },
    {
      onStatus: (ok) => { connected.value = ok; },
      onRtt: (ms) => { rttMs.value = ms; },
      onReconnectState: (active, attempt) => {
        reconnecting.value = active;
        reconnectAttempt.value = attempt;
      },
      onWelcome: (_id, list, info) => {
        clubs.value = list;
        if (info?.roomName) activeRoomName.value = info.roomName;
        if (info?.roomMode) roomMode.value = info.roomMode;
        if (info?.audio) {
          audioMgr.setCatalog(info.audio);
        }
        if (info?.sessionToken) {
          emit('session-ready', {
            roomId: info.roomId || props.roomId,
            roomName: info.roomName || activeRoomName.value || props.roomName,
            sessionToken: info.sessionToken,
            playerName: props.playerName,
            avatar: props.avatar,
            clubId: props.clubId,
          });
        }
        if (info?.resumed) {
          statusLogs.value.push({
            channel: 'system',
            text: '连接成功，已恢复当前战局角色状态。',
            ts: new Date().toTimeString().slice(0, 8),
          });
        }
      },
      onSnapshot: (s) => {
        snap.value = s;
        predictor.reconcile(s);
        rollbackCount.value = predictor.rollbackCount;
        audioMgr.syncBooks(s.bgmBooks, s.bgmReason, s.mapId);
      },
      onLog: (entry) => {
        let destTab: 'status' | 'news' | 'chat' = 'status';
        let targetList = statusLogs.value;
        if (entry.channel === 'broadcast') {
          destTab = 'news';
          targetList = newsLogs.value;
        } else if (entry.channel === 'chat_public' || entry.channel === 'chat_team') {
          destTab = 'chat';
          targetList = chatLogs.value;
        }
        targetList.push(entry);
        if (targetList.length > 80) targetList.shift();
        if (logTab.value !== destTab) {
          if (destTab === 'status') unreadStatus.value += 1;
          else if (destTab === 'news') unreadNews.value += 1;
          else unreadChat.value += 1;
        } else if (!logMinimized.value) {
          nextTick(() => {
            if (logListRef.value) {
              logListRef.value.scrollTop = logListRef.value.scrollHeight;
            }
          });
        }
      },
    },
  );

  inputTimer = window.setInterval(() => {
    if (systemMenuOpen.value || dragState.active) {
      pendingAttack = false;
      pendingActive = false;
      pendingMobTap = false;
      const seq = net.sendInput(0, 0, aimYaw, 0, aimDistM);
      predictor.predictStep(seq, 0, 0, snap.value);
      return;
    }

    let mx = 0;
    let my = 0;
    if (keys.has('KeyA') || keys.has('ArrowLeft')) mx -= 1;
    if (keys.has('KeyD') || keys.has('ArrowRight')) mx += 1;
    if (keys.has('KeyW') || keys.has('ArrowUp')) my -= 1;
    if (keys.has('KeyS') || keys.has('ArrowDown')) my += 1;

    let bits = 0;
    if (pendingAttack) { bits |= ACTION_ATTACK; pendingAttack = false; }
    if (pendingActive) { bits |= ACTION_ACTIVE; pendingActive = false; }
    if (pendingMobTap) { bits |= ACTION_MOBILITY_TAP; pendingMobTap = false; }
    if (shiftHeld || keys.has('ShiftLeft') || keys.has('ShiftRight') || keys.has('Space')) {
      bits |= ACTION_HOLD_MOBILITY;
    }
    if (lmbHeld || keys.has('KeyJ')) {
      bits |= ACTION_HOLD_ATTACK;
    }

    const seq = net.sendInput(mx, my, aimYaw, bits, aimDistM);
    predictor.predictStep(seq, mx, my, snap.value);
  }, 33);

  let lastFrameMs = performance.now();
  const frame = (now: number) => {
    const dtSec = Math.min(0.1, Math.max(0.001, (now - lastFrameMs) / 1000));
    lastFrameMs = now;
    if (snap.value) {
      const predPos = predictor.sampleVisualPos(dtSec);
      renderer.render(snap.value, predPos);
    }
    rafId = requestAnimationFrame(frame);
  };
  rafId = requestAnimationFrame(frame);
});

onBeforeUnmount(() => {
  window.removeEventListener('keydown', onKeyDown);
  window.removeEventListener('keyup', onKeyUp);
  window.removeEventListener('blur', onWindowBlur);
  window.removeEventListener('mousemove', onMouseMove);
  window.removeEventListener('mousedown', onMouseDown);
  window.removeEventListener('mouseup', onMouseUp);
  window.removeEventListener('contextmenu', onContextMenu);
  if (inputTimer !== null) clearInterval(inputTimer);
  if (rafId !== null) cancelAnimationFrame(rafId);
  net.disconnect();
  audioMgr.destroy();
  renderer.destroy();
});
</script>
