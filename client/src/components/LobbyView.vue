<template>
  <!-- ====================================================================
       NEO MODE: Tactical Command Center Dashboard
       ==================================================================== -->
  <div v-if="isNeoUi" class="mx-auto max-w-[1140px] space-y-5 text-left">
    <!-- Active Battle Resume Alert Banner -->
    <div
      v-if="activeSession"
      class="neo-card p-4 border-emerald-400/60 bg-emerald-950/35 flex flex-wrap items-center justify-between gap-4"
    >
      <div class="space-y-1">
        <div class="flex items-center gap-2">
          <span class="w-2 h-2 rounded-full bg-[#98fb98] animate-pulse"></span>
          <span class="font-bold text-sm text-[#98fb98]">正在进行的战局（大厅挂机中）</span>
          <span class="px-2 py-0.5 text-[11px] rounded-xs bg-amber-950/80 border border-amber-400/50 text-amber-200">
            15 分钟未返回将触发挂机离线斩杀
          </span>
        </div>
        <div class="text-xs text-slate-300 flex flex-wrap items-center gap-x-4 gap-y-1">
          <span>房间：<b class="text-teal-200">{{ activeSession.roomName }}</b></span>
          <span>角色：<b class="text-sky-300">{{ activeSession.playerName }}</b></span>
          <span>位置：<b class="text-slate-100">{{ activeSession.mapName || '战场中' }}</b></span>
          <span>挂机剩余：<b class="text-amber-300 font-mono neo-tabular">{{ formatAfkCountdown(activeSession.disconnectLeftSec) }}</b></span>
        </div>
      </div>
      <div class="flex items-center gap-2 shrink-0">
        <button type="button" class="neo-cta-primary text-xs" @click="$emit('resume-game')">
          <span>▶ 回到游戏</span>
        </button>
        <button
          type="button"
          class="dts-classic-btn !border-rose-500/60 !text-rose-300 hover:!border-rose-400"
          @click="$emit('forfeit-game')"
        >
          放弃本局
        </button>
      </div>
    </div>

    <!-- Hero 2-Column Command Grid -->
    <div class="grid grid-cols-1 lg:grid-cols-12 gap-4 items-stretch">
      <!-- Left (7 cols): World Telemetry Card -->
      <section class="lg:col-span-7 neo-card p-4 md:p-5 flex flex-col justify-between gap-4">
        <div>
          <div class="flex flex-wrap items-center justify-between gap-2 pb-3 border-b border-teal-400/20">
            <div>
              <div class="neo-eyebrow">TOKIWA SECTOR // 11区 2D 实时战术模式</div>
              <div class="flex items-center gap-2 mt-1">
                <span class="text-base font-bold text-slate-100">{{ overview?.version || 'PHPDTS-2D v0.2.0-beta.2' }}</span>
                <span v-if="primaryRoom" class="px-2 py-0.5 text-[11px] font-mono rounded-xs bg-teal-950/70 border border-teal-400/40 text-teal-200">
                  {{ primaryRoom.id }}
                </span>
              </div>
            </div>
            <div class="text-right">
              <div class="neo-eyebrow text-slate-400">SERVER CLOCK</div>
              <div class="text-xs font-mono text-sky-300 neo-tabular mt-0.5">{{ serverClockStr }}</div>
            </div>
          </div>

          <!-- Default Room Phase Ribbon -->
          <div class="mt-3 px-3 py-2 rounded-xs bg-[#070b13]/85 border border-slate-700/60 flex flex-wrap items-center justify-between gap-2 text-xs">
            <div class="flex items-center gap-2">
              <span class="text-slate-400">默认战区状态</span>
              <span v-if="primaryRoom" class="font-bold text-amber-300">{{ phaseLabel(primaryRoom) }}</span>
              <span v-else class="text-slate-500">读取中…</span>
            </div>
            <div v-if="primaryRoom" class="text-slate-300 font-mono neo-tabular">
              天气 <b class="text-cyan-200">{{ primaryRoom.weatherName }}</b> · 下一禁 <b class="text-amber-300">{{ Math.max(0, Math.ceil(primaryRoom.nextRestrictSec)) }}s</b>
            </div>
          </div>

          <!-- 4 KPI Telemetry Tiles -->
          <div class="grid grid-cols-2 sm:grid-cols-4 gap-2.5 mt-3">
            <div class="p-2.5 rounded-xs bg-[#080d17]/90 border border-slate-700/60">
              <div class="neo-eyebrow text-slate-400">ACTIVE ROOMS</div>
              <div class="text-xl font-black font-mono neo-tabular text-amber-300 mt-1">{{ overview?.rooms.length ?? 0 }}</div>
              <div class="text-[11px] text-slate-400">开放战房间</div>
            </div>
            <div class="p-2.5 rounded-xs bg-[#080d17]/90 border border-slate-700/60">
              <div class="neo-eyebrow text-slate-400">ALIVE / DEFAULT</div>
              <div class="text-xl font-black font-mono neo-tabular text-[#98fb98] mt-1">{{ primaryRoom?.alivePlayers ?? 0 }}</div>
              <div class="text-[11px] text-slate-400">默认房幸存</div>
            </div>
            <div class="p-2.5 rounded-xs bg-[#080d17]/90 border border-slate-700/60">
              <div class="neo-eyebrow text-slate-400">ONLINE OPERATORS</div>
              <div class="text-xl font-black font-mono neo-tabular text-sky-300 mt-1">{{ overview?.onlinePlayers ?? 0 }}</div>
              <div class="text-[11px] text-slate-400">全服实时在线</div>
            </div>
            <div class="p-2.5 rounded-xs bg-[#080d17]/90 border border-slate-700/60">
              <div class="neo-eyebrow text-slate-400">RESTRICTED</div>
              <div class="text-xl font-black font-mono neo-tabular text-rose-400 mt-1">
                {{ primaryRoom?.restrictedCount ?? 2 }}<span class="text-xs text-slate-400">/{{ primaryRoom?.totalMaps ?? 11 }}</span>
              </div>
              <div class="text-[11px] text-slate-400">初2禁·每+3·3禁强封</div>
            </div>
          </div>
        </div>

        <!-- Settlement + Admin Notice Footer -->
        <div class="space-y-2 pt-2 border-t border-slate-700/50 text-xs">
          <div class="flex flex-wrap items-center justify-between gap-2 text-slate-300">
            <span class="text-slate-400">近期结算档案：</span>
            <span v-if="latestMatch">
              <b class="text-slate-100">{{ latestMatchSummary.roomName || latestMatch.roomId }}</b>
              <span class="text-amber-300 ml-2">{{ latestMatchSummary.winnerName ? `胜者: ${latestMatchSummary.winnerName}` : latestMatch.endingType }}</span>
            </span>
            <span v-else class="text-slate-500">尚无已结算战局记录</span>
          </div>
          <div class="px-3 py-2 rounded-xs bg-teal-950/35 border border-teal-400/25 flex items-start gap-2 leading-relaxed">
            <span class="px-1.5 py-0.5 text-[10px] font-bold rounded-xs bg-amber-400/15 border border-amber-400/40 text-amber-300 shrink-0">站长公告</span>
            <span class="text-teal-100/90">{{ overview?.adminNotice || '加载公告中...' }}</span>
          </div>
        </div>
      </section>

      <!-- Right (5 cols): Operator Terminal / Login Card -->
      <section class="lg:col-span-5 neo-card p-4 md:p-5 flex flex-col justify-between gap-4">
        <div class="flex items-center justify-between pb-3 border-b border-teal-400/20">
          <div>
            <div class="neo-eyebrow">OPERATOR TERMINAL</div>
            <h2 class="text-base font-bold text-slate-100 mt-0.5">
              {{ user ? `参展者控制台 · ${user.displayName}` : '参展者身份认证' }}
            </h2>
          </div>
          <span
            class="px-2 py-0.5 text-[10px] font-mono rounded-xs border"
            :class="user ? 'border-emerald-400/50 bg-emerald-950/60 text-emerald-300' : 'border-slate-600 bg-slate-900/70 text-slate-400'"
          >
            {{ user ? 'ONLINE' : 'GUEST' }}
          </span>
        </div>

        <template v-if="!user">
          <div class="space-y-3 flex-1 flex flex-col justify-center">
            <div>
              <label class="block text-[11px] text-slate-400 mb-1">账号名</label>
              <input
                v-model="usernameInput"
                type="text"
                maxlength="24"
                placeholder="username"
                class="w-full"
                @keyup.enter="submitLogin"
              />
            </div>
            <div>
              <label class="block text-[11px] text-slate-400 mb-1">密码</label>
              <input
                v-model="passwordInput"
                type="password"
                maxlength="32"
                placeholder="••••••"
                class="w-full"
                @keyup.enter="submitLogin"
              />
            </div>
            <div v-if="authError" class="text-xs text-rose-400 bg-rose-950/40 border border-rose-500/40 px-2.5 py-1.5 rounded-xs">
              {{ authError }}
            </div>
          </div>

          <div class="space-y-2 pt-2">
            <div class="flex items-center gap-2">
              <button type="button" class="neo-cta-primary flex-1 text-sm" :disabled="authBusy" @click="submitLogin">
                {{ authBusy ? '认证中…' : '登录游戏' }}
              </button>
              <button type="button" class="dts-classic-btn py-2" @click="go('/register')">
                账号注册
              </button>
            </div>
            <button
              type="button"
              class="dts-classic-btn w-full py-2 !text-teal-200 !border-teal-400/40 hover:!border-teal-300"
              @click="go('/entry')"
            >
              免登录 · 游客快捷入场
            </button>
          </div>
        </template>

        <template v-else>
          <div class="flex items-center gap-3.5 p-3 rounded-xs bg-[#070b13]/85 border border-teal-400/20">
            <img
              :src="`/img/${user.avatar}`"
              alt="avatar"
              class="w-14 h-14 object-cover rounded-xs border-2 border-teal-400/55 bg-[#0b0d12] shrink-0"
            />
            <div class="min-w-0 flex-1 space-y-1">
              <div class="flex items-center gap-2 flex-wrap">
                <span class="font-bold text-base text-slate-100 truncate">{{ user.displayName }}</span>
                <span
                  class="px-1.5 py-0.5 text-[10px] font-bold rounded-xs border"
                  :class="user.role === 'admin' ? 'border-amber-400/60 bg-amber-950/60 text-amber-300' : 'border-teal-400/50 bg-teal-950/60 text-teal-200'"
                >
                  {{ user.role === 'admin' ? '管理员' : '参展者' }}
                </span>
              </div>
              <div class="text-xs text-slate-400 font-mono truncate">ID: {{ user.username }}</div>
            </div>
          </div>

          <div class="space-y-2">
            <button
              v-if="activeSession"
              type="button"
              class="neo-cta-primary w-full py-2.5 text-sm"
              @click="$emit('resume-game')"
            >
              ▶ 回到游戏 [{{ formatAfkCountdown(activeSession.disconnectLeftSec) }}]
            </button>
            <button
              v-else
              type="button"
              class="neo-cta-primary w-full py-2.5 text-sm"
              @click="go('/entry')"
            >
              ▶ 参加游戏 · 整备入场
            </button>

            <div class="flex flex-wrap gap-2">
              <button type="button" class="dts-classic-btn flex-1" @click="go('/profile')">账号资料</button>
              <button
                v-if="user.role === 'admin'"
                type="button"
                class="dts-classic-btn flex-1 !text-amber-300 !border-amber-500/50"
                @click="go('/admin')"
              >
                管理后台
              </button>
              <button
                type="button"
                class="dts-classic-btn !text-rose-300 !border-rose-600/50"
                @click="$emit('logout')"
              >
                退出登录
              </button>
            </div>
          </div>

          <div v-if="authError" class="text-xs text-rose-400">{{ authError }}</div>
        </template>
      </section>
    </div>

    <!-- Room Operations Deck -->
    <section class="neo-card p-4 md:p-5 space-y-3">
      <div class="flex flex-wrap items-center justify-between gap-3 pb-3 border-b border-teal-400/20">
        <div>
          <div class="neo-eyebrow">OPERATIONS // ACTIVE ROOMS</div>
          <div class="flex items-center gap-2 mt-0.5">
            <h2 class="text-base font-bold text-slate-100">游戏房间列表</h2>
            <span class="px-2 py-0.5 text-[11px] font-mono rounded-xs bg-slate-800/90 border border-slate-600 text-teal-200">
              {{ overview?.rooms.length ?? 0 }} 个独立房间开放
            </span>
          </div>
        </div>

        <div class="flex flex-wrap items-center gap-2">
          <input
            v-if="user"
            v-model="newRoomName"
            type="text"
            maxlength="32"
            placeholder="输入新房间名称..."
            class="w-44"
          />
          <button
            v-if="user"
            type="button"
            class="dts-classic-btn !border-teal-400/55 !text-teal-200 font-bold"
            :disabled="createBusy"
            @click="createNewRoom"
          >
            {{ createBusy ? '创建中…' : '+ 创建新房间' }}
          </button>
          <button type="button" class="dts-classic-btn" @click="refreshLobby">↻ 刷新列表</button>
        </div>
      </div>

      <div class="overflow-x-auto">
        <table class="w-full text-xs border-collapse">
          <thead>
            <tr class="text-[11px] text-slate-400 border-b border-slate-700/60 bg-[#080d17]/75">
              <th class="py-2 px-3 text-left font-mono w-24">房间编号</th>
              <th class="py-2 px-3 text-left">房间名称 / 房主</th>
              <th class="py-2 px-3 text-left w-40">阶段 / 天气</th>
              <th class="py-2 px-3 text-center w-28">禁区进度</th>
              <th class="py-2 px-3 text-center w-32">存活 / 在线</th>
              <th class="py-2 px-3 text-right w-32">部署操作</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-800/80">
            <tr v-if="!(overview?.rooms?.length)">
              <td class="py-8 text-center text-slate-400" colspan="6">正在等待房管模块同步房间列表…</td>
            </tr>
            <tr
              v-for="rm in overview?.rooms ?? []"
              :key="rm.id"
              class="hover:bg-teal-950/20 transition-colors"
            >
              <td class="py-2.5 px-3 font-mono font-bold text-amber-300">{{ rm.id }}</td>
              <td class="py-2.5 px-3">
                <div class="flex flex-wrap items-center gap-2">
                  <span class="font-bold text-sm text-slate-100">{{ rm.name }}</span>
                  <span
                    class="px-1.5 py-0.5 text-[10px] font-bold rounded-xs border"
                    :class="rm.mode === 'demo' ? 'border-amber-400/60 bg-amber-950/50 text-amber-300' : 'border-teal-400/50 bg-teal-950/50 text-teal-200'"
                  >{{ rm.mode === 'demo' ? '练习房间' : '快速模式' }}</span>
                </div>
                <div class="text-[11px] text-slate-400 mt-0.5">房主: {{ rm.createdBy }}</div>
              </td>
              <td class="py-2.5 px-3">
                <div class="flex items-center gap-1.5">
                  <span
                    class="w-1.5 h-1.5 rounded-full shrink-0"
                    :class="rm.phase === 'ended' ? 'bg-rose-400' : rm.phase === 'combo' ? 'bg-amber-400' : 'bg-[#98fb98]'"
                  ></span>
                  <span
                    class="font-bold"
                    :class="rm.phase === 'ended' ? 'text-rose-300' : rm.phase === 'combo' ? 'text-amber-300' : 'text-sky-300'"
                  >{{ phaseLabel(rm) }}</span>
                </div>
                <div class="text-[11px] text-slate-400 font-mono neo-tabular mt-0.5">
                  {{ rm.weatherName }} · {{ Math.max(0, Math.ceil(rm.nextRestrictSec)) }}s
                </div>
              </td>
              <td class="py-2.5 px-3 text-center">
                <div class="font-mono neo-tabular text-slate-200">{{ rm.restrictedCount }}/{{ rm.totalMaps }}</div>
                <div class="w-16 h-1.5 mx-auto mt-1 bg-slate-800 rounded-full overflow-hidden">
                  <div
                    class="h-full bg-rose-400/85"
                    :style="{ width: `${Math.min(100, Math.round((rm.restrictedCount / Math.max(1, rm.totalMaps || 11)) * 100))}%` }"
                  ></div>
                </div>
              </td>
              <td class="py-2.5 px-3 text-center font-mono neo-tabular">
                <span class="text-[#98fb98] font-bold">{{ rm.alivePlayers }}</span>
                <span class="text-slate-400">/{{ rm.validPlayers }}</span>
                <div class="text-[11px] text-slate-400">{{ rm.onlineSubscribers }} 在线</div>
              </td>
              <td class="py-2.5 px-3 text-right">
                <button
                  v-if="activeSession && activeSession.roomId === rm.id"
                  type="button"
                  class="neo-cta-primary !py-1.5 !px-3 text-xs"
                  @click="$emit('resume-game')"
                >
                  回到游戏
                </button>
                <button
                  v-else
                  type="button"
                  class="dts-classic-btn !border-teal-400/60 !text-teal-200 font-bold hover:!bg-teal-950/60"
                  @click="selectEntryRoom(rm)"
                >
                  {{ rm.phase === 'ended' ? '等待重开/入场' : '整备入场 →' }}
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <div v-if="roomError" class="text-xs text-rose-400">{{ roomError }}</div>
    </section>

    <!-- Newcomer Quick Briefing Bar -->
    <div class="neo-card px-4 py-3 flex flex-wrap items-center justify-between gap-3 text-xs">
      <div class="flex items-center gap-2 text-slate-200">
        <span class="px-1.5 py-0.5 text-[10px] font-bold rounded-xs bg-teal-500/20 border border-teal-400/50 text-teal-200">GUIDE</span>
        <span>初次进入常磐市 2D 实时战场？建议先查阅操作说明、合成配方与社团机制。</span>
      </div>
      <div class="flex flex-wrap items-center gap-2">
        <button type="button" class="dts-classic-btn !text-amber-300 !border-amber-400/50" @click="go('/help/intro')">
          玩法与操作指南
        </button>
        <button type="button" class="dts-classic-btn" @click="go('/help/mix')">合成表</button>
        <button type="button" class="dts-classic-btn" @click="go('/help/map')">地图刷新</button>
        <button type="button" class="dts-classic-btn" @click="go('/help/npc')">NPC图鉴</button>
      </div>
    </div>
  </div>

  <!-- ====================================================================
       CLASSIC MODE: Preserved Original Lobby Layout
       ==================================================================== -->
  <div v-else class="mx-auto max-w-[980px] space-y-4">
    <!-- Classic index.htm 2-Column Top Grid -->
    <div class="flex flex-wrap justify-center items-start gap-4">
      <!-- Left Game World Summary Table -->
      <table class="dts-table text-left" style="width: 470px; max-width: 100%;">
        <tbody>
          <tr>
            <td class="b1" colspan="2">
              <span class="clan">{{ overview?.version || 'PHPDTS-2D v0.2.0-beta.2' }}</span> ·
              <span class="yellow">11区 2D 实时战术模式</span>
              <span v-if="primaryRoom" class="evergreen ml-1">[{{ primaryRoom.id }}]</span>
            </td>
          </tr>
          <tr>
            <td class="b2" style="width: 135px;">服务器时间</td>
            <td class="b3 clan">{{ serverClockStr }}</td>
          </tr>
          <tr>
            <td class="b2">默认房间状态</td>
            <td class="b3">
              <template v-if="primaryRoom">
                <span class="yellow b">{{ phaseLabel(primaryRoom) }}</span>
                <span class="grey ml-2">({{ primaryRoom.weatherName }} · 下一禁 {{ Math.max(0, Math.ceil(primaryRoom.nextRestrictSec)) }}s)</span>
              </template>
              <span v-else class="grey">读取中…</span>
            </td>
          </tr>
          <tr>
            <td class="b2">禁区与地图</td>
            <td class="b3">
              初始 <span class="yellow">2</span> 禁 / 每禁 <span class="yellow">+3</span> 区 / 3禁强封 ·
              当前已禁 <span class="red">{{ primaryRoom?.restrictedCount ?? 2 }}</span> / {{ primaryRoom?.totalMaps ?? 11 }} 区
            </td>
          </tr>
          <tr>
            <td class="b2">参加 / 生存 / 死亡</td>
            <td class="b3">
              活跃房间 <span class="yellow">{{ overview?.rooms.length ?? 0 }}</span> 间 ·
              默认房存活 <span class="lime">{{ primaryRoom?.alivePlayers ?? 0 }}</span> 人 ·
              全服在线 <span class="clan">{{ overview?.onlinePlayers ?? 0 }}</span> 人
            </td>
          </tr>
          <tr>
            <td class="b2">近期结算档案</td>
            <td class="b3">
              <template v-if="latestMatch">
                <span class="linen">{{ latestMatchSummary.roomName || latestMatch.roomId }}</span>
                <span class="yellow ml-2">{{ latestMatchSummary.winnerName ? `胜者: ${latestMatchSummary.winnerName}` : latestMatch.endingType }}</span>
              </template>
              <span v-else class="grey">尚无已结算战局记录</span>
            </td>
          </tr>
        </tbody>
      </table>

      <!-- Right Account Login / Control Box -->
      <table class="dts-table text-left" style="width: 360px; max-width: 100%;">
        <tbody>
          <tr>
            <td class="b1" colspan="2">
              {{ user ? `参展者控制台 (${user.displayName})` : '参展者登录' }}
            </td>
          </tr>

          <template v-if="!user">
            <tr>
              <td class="b2" style="width: 90px;">账号名</td>
              <td class="b3">
                <input
                  v-model="usernameInput"
                  type="text"
                  size="20"
                  maxlength="24"
                  placeholder="username"
                  @keyup.enter="submitLogin"
                />
              </td>
            </tr>
            <tr>
              <td class="b2">密码</td>
              <td class="b3">
                <input
                  v-model="passwordInput"
                  type="password"
                  size="20"
                  maxlength="32"
                  placeholder="••••••"
                  @keyup.enter="submitLogin"
                />
              </td>
            </tr>
            <tr>
              <td class="b3 text-center" colspan="2" style="padding: 8px;">
                <div class="flex justify-center gap-2">
                  <button type="button" class="dts-classic-btn" :disabled="authBusy" @click="submitLogin">
                    {{ authBusy ? '登录中…' : '登录游戏' }}
                  </button>
                  <button type="button" class="dts-classic-btn" @click="go('/register')">
                    账号注册
                  </button>
                  <button type="button" class="dts-classic-btn evergreen" @click="go('/entry')">
                    游客入场
                  </button>
                </div>
              </td>
            </tr>
          </template>

          <template v-else>
            <tr>
              <td class="b2" style="width: 100px;">身份 / 头像</td>
              <td class="b3">
                <div class="flex items-center justify-center gap-2">
                  <img :src="`/img/${user.avatar}`" alt="avatar" class="w-8 h-8 object-cover border border-[#555]" />
                  <span>{{ user.displayName }}</span>
                  <span :class="user.role === 'admin' ? 'yellow b' : 'evergreen'">
                    [{{ user.role === 'admin' ? '管理员' : '参展者' }}]
                  </span>
                </div>
              </td>
            </tr>
            <tr>
              <td class="b2">账号名</td>
              <td class="b3 clan">{{ user.username }}</td>
            </tr>
            <tr>
              <td class="b3 text-center" colspan="2" style="padding: 8px;">
                <div class="flex flex-wrap justify-center gap-2">
                  <button
                    v-if="activeSession"
                    type="button"
                    class="b_button bc_black lime b"
                    @click="$emit('resume-game')"
                  >
                    &gt;&gt; 回到游戏 [{{ formatAfkCountdown(activeSession.disconnectLeftSec) }}]
                  </button>
                  <button v-else type="button" class="b_button bc_black lime b" @click="go('/entry')">
                    &gt;&gt; 参加游戏 (整备入场)
                  </button>
                  <button type="button" class="dts-classic-btn" @click="go('/profile')">账号资料</button>
                  <button v-if="user.role === 'admin'" type="button" class="dts-classic-btn yellow" @click="go('/admin')">
                    管理后台
                  </button>
                  <button type="button" class="dts-classic-btn red" @click="$emit('logout')">退出登录</button>
                </div>
              </td>
            </tr>
          </template>

          <tr v-if="authError">
            <td class="b3 text-center red" colspan="2">{{ authError }}</td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Active Battle Resume Card (when AFK in lobby) -->
    <table v-if="activeSession" class="dts-table w-full max-w-[846px] text-left">
      <tbody>
        <tr>
          <td class="b1 text-left">
            <span class="lime b">正在进行的战局（大厅挂机中）</span>
            <span class="yellow ml-2">15 分钟未返回将触发挂机离线斩杀</span>
          </td>
        </tr>
        <tr>
          <td class="b3 text-left" style="padding: 8px 12px;">
            <div class="flex flex-wrap items-center justify-between gap-3">
              <div class="text-xs leading-relaxed">
                房间：<b class="evergreen">{{ activeSession.roomName }}</b>
                <span class="mx-2 text-slate-500">|</span>
                角色：<b class="clan">{{ activeSession.playerName }}</b>
                <span class="mx-2 text-slate-500">|</span>
                位置：<b class="text-slate-200">{{ activeSession.mapName || '战场中' }}</b>
                <span class="mx-2 text-slate-500">|</span>
                挂机剩余：<b class="yellow font-mono">{{ formatAfkCountdown(activeSession.disconnectLeftSec) }}</b>
              </div>
              <div class="flex items-center gap-2">
                <button
                  type="button"
                  class="dts-classic-btn !border-[#98fb98] !text-[#98fb98] b"
                  @click="$emit('resume-game')"
                >
                  &gt;&gt; 回到游戏
                </button>
                <button type="button" class="dts-classic-btn red" @click="$emit('forfeit-game')">
                  放弃本局
                </button>
              </div>
            </div>
          </td>
        </tr>
      </tbody>
    </table>

    <!-- Admin Notice Box -->
    <table class="dts-table w-full max-w-[846px] text-left">
      <tbody>
        <tr>
          <td class="b1 text-left">站长公告 &amp; 系统信息</td>
        </tr>
        <tr>
          <td class="b3 text-left leading-relaxed" style="padding: 8px 12px;">
            <span class="yellow">[公告]</span>
            <span class="evergreen ml-1.5">{{ overview?.adminNotice || '加载公告中...' }}</span>
          </td>
        </tr>
      </tbody>
    </table>

    <!-- Room Management Table -->
    <table class="dts-table w-full max-w-[846px]">
      <thead>
        <tr>
          <td class="b1" colspan="6">
            <div class="flex flex-wrap items-center justify-between gap-2 px-1">
              <span>游戏房间列表（当前开放 {{ overview?.rooms.length ?? 0 }} 个独立房间）</span>
              <div class="flex flex-wrap items-center gap-2 font-normal">
                <input
                  v-if="user"
                  v-model="newRoomName"
                  type="text"
                  maxlength="32"
                  placeholder="新房间名称"
                  class="w-40"
                />
                <button
                  v-if="user"
                  type="button"
                  class="dts-classic-btn"
                  :disabled="createBusy"
                  @click="createNewRoom"
                >
                  {{ createBusy ? '创建中…' : '+ 创建新房间' }}
                </button>
                <button type="button" class="dts-classic-btn" @click="refreshLobby">刷新列表</button>
              </div>
            </div>
          </td>
        </tr>
        <tr>
          <td class="b2" style="width: 100px;">房间编号</td>
          <td class="b2">房间名称 / 房主</td>
          <td class="b2" style="width: 140px;">阶段 / 天气</td>
          <td class="b2" style="width: 90px;">禁区进度</td>
          <td class="b2" style="width: 110px;">存活 / 在线</td>
          <td class="b2" style="width: 130px;">操作</td>
        </tr>
      </thead>
      <tbody>
        <tr v-if="!(overview?.rooms?.length)">
          <td class="b3 grey py-4" colspan="6">正在等待房管模块同步房间列表…</td>
        </tr>
        <tr v-for="rm in overview?.rooms ?? []" :key="rm.id">
          <td class="b3 yellow b">{{ rm.id }}</td>
          <td class="b3 text-left">
            <span class="evergreen b">{{ rm.name }}</span>
            <span
              class="ml-1 px-1 py-0.2 text-[10px] border"
              :class="rm.mode === 'demo' ? 'border-amber-500/70 text-amber-300' : 'border-emerald-500/60 text-[#98fb98]'"
            >{{ rm.mode === 'demo' ? '练习房间' : '快速模式' }}</span>
            <span class="grey text-[11px] ml-1">(房主: {{ rm.createdBy }})</span>
          </td>
          <td class="b3">
            <span :class="rm.phase === 'ended' ? 'red b' : (rm.phase === 'combo' ? 'yellow b' : 'clan b')">
              {{ phaseLabel(rm) }}
            </span>
            <div class="grey text-[11px]">{{ rm.weatherName }} · {{ Math.max(0, Math.ceil(rm.nextRestrictSec)) }}s</div>
          </td>
          <td class="b3 font-mono">{{ rm.restrictedCount }}/{{ rm.totalMaps }}</td>
          <td class="b3 font-mono">
            <span class="lime">{{ rm.alivePlayers }}</span>/{{ rm.validPlayers }}
            <span class="grey">({{ rm.onlineSubscribers }}在线)</span>
          </td>
          <td class="b3">
            <button
              v-if="activeSession && activeSession.roomId === rm.id"
              type="button"
              class="dts-classic-btn !border-[#98fb98] !text-[#98fb98] b"
              @click="$emit('resume-game')"
            >
              &gt;&gt; 回到游戏
            </button>
            <button v-else type="button" class="dts-classic-btn evergreen b" @click="selectEntryRoom(rm)">
              {{ rm.phase === 'ended' ? '等待重开/入场' : '&gt;&gt; 整备入场' }}
            </button>
          </td>
        </tr>
      </tbody>
    </table>

    <div v-if="roomError" class="red text-xs">{{ roomError }}</div>

    <!-- Classic Newcomer Hint Line -->
    <div class="pt-1">
      <span class="evergreen text-[15px] b">
        新手玩家或初次游玩玩家，建议先阅读
        <a href="/help/intro" class="yellow underline" @click.prevent="go('/help/intro')">游戏帮助 &amp; 2D 操作指南</a>
        ！
      </span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue';
import { apiCreateRoom, apiLobbyOverview, apiLogin } from '../game/api';
import { formatAfkCountdown, type ActiveBattleSession } from '../game/session';
import { isNeoUi } from '../game/uiTheme';
import type { AuthUser, LobbyOverview, RoomSummary } from '../game/types';
import { navigateTo, type AppRoutePath } from '../router';

const props = defineProps<{
  token: string;
  user: AuthUser | null;
  playerName: string;
  avatar: string;
  clubId: number;
  activeSession?: ActiveBattleSession | null;
}>();

const emit = defineEmits<{
  (e: 'auth-success', token: string, user: AuthUser): void;
  (e: 'logout'): void;
  (e: 'select-entry-room', roomId: string): void;
  (e: 'resume-game'): void;
  (e: 'forfeit-game'): void;
}>();

const overview = ref<LobbyOverview | null>(null);
const usernameInput = ref('');
const passwordInput = ref('');
const authBusy = ref(false);
const authError = ref('');

const newRoomName = ref('');
const createBusy = ref(false);
const roomError = ref('');

const nowTs = ref(Date.now());
let pollTimer: number | null = null;
let clockTimer: number | null = null;

const primaryRoom = computed(() => overview.value?.rooms?.[0] ?? null);
const latestMatch = computed(() => overview.value?.recentMatches?.[0] ?? null);
const latestMatchSummary = computed(() => {
  if (!latestMatch.value?.summaryJson) return {};
  try {
    return JSON.parse(latestMatch.value.summaryJson);
  } catch {
    return {};
  }
});

const serverClockStr = computed(() => {
  const d = new Date(nowTs.value);
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${d.getFullYear()}年${d.getMonth() + 1}月${d.getDate()}日 ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`;
});

function go(target: AppRoutePath): void {
  navigateTo(target);
}

function phaseLabel(rm: RoomSummary): string {
  if (rm.phase === 'ended') return '已结束';
  if (rm.phase === 'combo') return `${rm.restrictStage}/${rm.maxRestrictStages}禁 · 连斗`;
  return `${rm.restrictStage}/${rm.maxRestrictStages}禁 · 正常`;
}

async function refreshLobby(): Promise<void> {
  try {
    overview.value = await apiLobbyOverview();
  } catch {
    // Keep existing overview snapshot if temporary fetch fails
  }
}

async function submitLogin(): Promise<void> {
  authError.value = '';
  if (!usernameInput.value.trim() || !passwordInput.value) {
    authError.value = '请输入用户名和密码';
    return;
  }
  authBusy.value = true;
  try {
    const res = await apiLogin({
      username: usernameInput.value.trim(),
      password: passwordInput.value,
    });
    passwordInput.value = '';
    emit('auth-success', res.token, res.user);
  } catch (e: any) {
    authError.value = e?.message || '登录失败';
  } finally {
    authBusy.value = false;
  }
}

async function createNewRoom(): Promise<void> {
  if (!props.token) return;
  roomError.value = '';
  createBusy.value = true;
  try {
    await apiCreateRoom(props.token, { name: newRoomName.value.trim(), mode: 'quick' });
    newRoomName.value = '';
    await refreshLobby();
  } catch (e: any) {
    roomError.value = e?.message || '新建房间失败';
  } finally {
    createBusy.value = false;
  }
}

function selectEntryRoom(rm: RoomSummary): void {
  emit('select-entry-room', rm.id);
}

onMounted(() => {
  void refreshLobby();
  pollTimer = window.setInterval(refreshLobby, 5000);
  clockTimer = window.setInterval(() => {
    nowTs.value = Date.now();
  }, 1000);
});

onBeforeUnmount(() => {
  if (pollTimer !== null) clearInterval(pollTimer);
  if (clockTimer !== null) clearInterval(clockTimer);
});
</script>
