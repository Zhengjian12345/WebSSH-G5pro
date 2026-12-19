<template>
  <div class="page">
    <div class="child">
    <!-- 页面头部 -->
    <div class="page-header">
      <div class="title-section">
        <h1 class="title">
          <div class="uptime-value" @click="handleUptimeSecretClick">
            已运行{{ formatUptime(deviceInfo.device_uptime as any) }}
          </div>
        </h1>
        <div class="status-indicator">
          <div :class="['status-dot', connectionStatusClass]"></div>
          <span class="status-text">{{ connectionStatusText }}</span>
        </div>
      </div>

      <div class="controls">
        <div class="top-status-controls">
          <div style="display: flex; position: relative">
            <span class="uptime-label">{{ netWorkProvider }} {{ networkType }}{{ is5GA ? 'A' : '' }}</span>
          </div>

          <div v-if="false" style="display: flex; align-items: center">
            <div
              :class="[
                'battery',
                batteryStateClass,
                {
                  charging:
                    deviceInfo?.bat_charger_connect &&
                    deviceInfo.bat_charger_connect == '1',
                },
              ]">
              <div
                class="battery-level"
                :style="{ width: `${deviceInfo.bat_percent || '0'}%` }"></div>
              <div class="battery-head"></div>
              <!-- 充电状态 -->
              <div class="battery-charging">⚡</div>
            </div>
            <span class="battery-percent" v-if="deviceInfo.bat_percent"
              >{{ deviceInfo.bat_percent }}%</span
            >
          </div>
        </div>

        <div class="quick-actions-grid">
          <button
            class="quick-action-button"
            :class="{ active: autoRefresh }"
            @click="toggleAutoRefresh"
          >
            <span class="quick-action-icon">{{ autoRefresh ? 'ON' : 'OFF' }}</span>
            <span class="quick-action-copy">
              <span class="quick-action-title">{{ autoRefresh ? '自动刷新中' : '自动刷新' }}</span>
              <span class="quick-action-subtitle">{{ autoRefresh ? '点击停止刷新' : '点击开始刷新' }}</span>
            </span>
          </button>

          <button
            v-if="false"
            class="quick-action-button adb-action-button"
            :class="{ active: usbStatus?.connect == 1 }"
            @click="handleOpenAdbClick"
          >
            <span class="quick-action-icon">ADB</span>
            <span class="quick-action-copy">
              <span class="quick-action-title">开启 ADB</span>
              <span class="quick-action-subtitle">{{ usbStatus?.connect == 1 ? 'USB 已连接' : '等待 USB 连接' }}</span>
            </span>
          </button>

          <button class="quick-action-button" @click="openNetworkSettingsDialog">
            <span class="quick-action-icon">Net</span>
            <span class="quick-action-copy">
              <span class="quick-action-title">网络设置</span>
              <span class="quick-action-subtitle">{{ networkSettingsSummary }}</span>
            </span>
          </button>

          <button
            class="quick-action-button speedtest-action-button"
            :class="{ active: localSpeedTest.running || smsForward.running }"
            @click="() => openSystemToolsDialog()"
          >
            <span class="quick-action-icon">SYS</span>
            <span class="quick-action-copy">
              <span class="quick-action-title">系统工具</span>
              <span class="quick-action-subtitle">{{ systemToolsSummary }}</span>
            </span>
          </button>

          <button
            class="quick-action-button mm-action-button"
            :class="{ active: mmStatus.running }"
            @click="openMmDialog"
          >
            <span class="mm-connectivity-dot" :class="mmConnectivity"
              role="status" :aria-label="mmConnectivityLabel" :title="mmConnectivityLabel"></span>
            <span class="quick-action-icon">MH</span>
            <span class="quick-action-copy">
              <span class="quick-action-title">Mihomo</span>
              <span class="quick-action-subtitle">{{ mmStatus.running ? '代理运行中' : '代理已停止' }}</span>
            </span>
          </button>

          <button
            class="quick-action-button"
            @click="fixTimeDialogVisible = true; refreshDeviceTime()"
          >
            <span class="quick-action-icon">FT</span>
            <span class="quick-action-copy">
              <span class="quick-action-title">修复时间</span>
              <span class="quick-action-subtitle">校正系统时钟</span>
            </span>
          </button>

          <button
            class="wifi-mode-button"
            :class="{ active: wifiInfo.highPerformance, saving: wifiSettingsSaving }"
            :disabled="wifiSettingsSaving !== ''"
            @click="openWifiSettingsDialog"
          >
            <span class="wifi-mode-icon">{{ wifiInfo.highPerformance ? 'HP' : 'PS' }}</span>
            <span class="wifi-mode-copy">
              <span class="wifi-mode-title">WiFi 设置</span>
              <span class="wifi-mode-action">{{ wifiSettingsSummary }}</span>
            </span>
          </button>

        </div>

      </div>
    </div>

    <!-- 加载状态 -->
    <div v-if="loading && !dataReady" class="loading">
      <div class="loading-spinner"></div>
      <p>正在加载数据...</p>
    </div>

    <!-- 错误状态 -->
    <div v-else-if="error" class="error">
      <div class="error-icon">⚠️</div>
      <h3>加载失败</h3>
      <p style="margin: 10px 0">{{ error }}</p>
    </div>

    <!-- 数据展示 -->
    <div v-else-if="dataReady" class="content">
      <div class="top-cards">
        <!-- NR 5G 信号卡片 -->
        <div class="card" v-if="networkType === '5G'">
          <div class="card-header">
            <h3 class="hd">
              <img style="width: 24px" :src="NetworkIcon" alt="" />5G 信号
            </h3>
            <div class="card-tags">
              <span :class="['tag', 'conn-status', connectStatusTag.className]">{{ connectStatusTag.text }}</span>
              <span :class="['tag', getNetworkSignalStatus('nr').className]">
                信号{{ getNetworkSignalStatus('nr').text }}
              </span>
            </div>
          </div>
          <div class="card-content">
            <div class="signal-grid">
              <div class="signal-item">
                <div class="signal-label-row">
                  <span class="signal-label-help">
                    <span class="label">RSRP</span>
                    <button
                      type="button"
                      class="signal-help-trigger"
                      :aria-expanded="isSignalHelpOpen('nr', 'rsrp')"
                      @click="toggleSignalHelp('nr', 'rsrp')">*</button>
                  </span>
                  <span :class="['signal-status', getSignalDisplayStatus('nr', 'rsrp', d.nr5g_rsrp).className]">
                    {{ getSignalDisplayStatus('nr', 'rsrp', d.nr5g_rsrp).text }}
                  </span>
                </div>
                <div class="progress-bar">
                  <div
                    class="progress-fill"
                    :class="getSignalDisplayStatus('nr', 'rsrp', d.nr5g_rsrp).className"
                    :style="{ width: getRsrpPercent(d.nr5g_rsrp) + '%' }"></div>
                  <span class="progress-text">{{ formatDbm(d.nr5g_rsrp) }}</span>
                </div>
                <div v-if="isSignalHelpOpen('nr', 'rsrp')" class="signal-help-panel">
                  <div class="signal-help-title">{{ signalHelpMap.rsrp.title }}</div>
                  <div class="signal-help-desc">{{ signalHelpMap.rsrp.description }}</div>
                  <div class="signal-help-ranges">
                    <div v-for="item in signalHelpMap.rsrp.ranges" :key="item.label">
                      <span :class="['signal-help-dot', item.className]"></span>
                      <span>{{ item.label }}</span>
                    </div>
                  </div>
                </div>
              </div>
              <div class="signal-item">
                <div class="signal-label-row">
                  <span class="signal-label-help">
                    <span class="label">RSRQ</span>
                    <button
                      type="button"
                      class="signal-help-trigger"
                      :aria-expanded="isSignalHelpOpen('nr', 'rsrq')"
                      @click="toggleSignalHelp('nr', 'rsrq')">*</button>
                  </span>
                  <span :class="['signal-status', getSignalDisplayStatus('nr', 'rsrq', d.nr5g_rsrq).className]">
                    {{ getSignalDisplayStatus('nr', 'rsrq', d.nr5g_rsrq).text }}
                  </span>
                </div>
                <div class="progress-bar">
                  <div
                    class="progress-fill"
                    :class="getSignalDisplayStatus('nr', 'rsrq', d.nr5g_rsrq).className"
                    :style="{ width: getRsrqPercent(d.nr5g_rsrq) + '%' }"></div>
                  <span class="progress-text">{{ formatDb(d.nr5g_rsrq) }}</span>
                </div>
                <div v-if="isSignalHelpOpen('nr', 'rsrq')" class="signal-help-panel">
                  <div class="signal-help-title">{{ signalHelpMap.rsrq.title }}</div>
                  <div class="signal-help-desc">{{ signalHelpMap.rsrq.description }}</div>
                  <div class="signal-help-ranges">
                    <div v-for="item in signalHelpMap.rsrq.ranges" :key="item.label">
                      <span :class="['signal-help-dot', item.className]"></span>
                      <span>{{ item.label }}</span>
                    </div>
                  </div>
                </div>
              </div>
              <div class="signal-item">
                <div class="signal-label-row">
                  <span class="signal-label-help">
                    <span class="label">SINR</span>
                    <button
                      type="button"
                      class="signal-help-trigger"
                      :aria-expanded="isSignalHelpOpen('nr', 'sinr')"
                      @click="toggleSignalHelp('nr', 'sinr')">*</button>
                  </span>
                  <span :class="['signal-status', getSignalDisplayStatus('nr', 'sinr', d.nr5g_snr).className]">
                    {{ getSignalDisplayStatus('nr', 'sinr', d.nr5g_snr).text }}
                  </span>
                </div>
                <div class="progress-bar">
                  <div
                    class="progress-fill"
                    :class="getSignalDisplayStatus('nr', 'sinr', d.nr5g_snr).className"
                    :style="{ width: getSnrPercent(d.nr5g_snr) + '%' }"></div>
                  <span class="progress-text">{{ formatSnr(d.nr5g_snr) }}</span>
                </div>
                <div v-if="isSignalHelpOpen('nr', 'sinr')" class="signal-help-panel">
                  <div class="signal-help-title">{{ signalHelpMap.sinr.title }}</div>
                  <div class="signal-help-desc">{{ signalHelpMap.sinr.description }}</div>
                  <div class="signal-help-ranges">
                    <div v-for="item in signalHelpMap.sinr.ranges" :key="item.label">
                      <span :class="['signal-help-dot', item.className]"></span>
                      <span>{{ item.label }}</span>
                    </div>
                  </div>
                </div>
              </div>
              <div class="signal-item">
                <div class="signal-label-row">
                  <span class="signal-label-help">
                    <span class="label">RSSI</span>
                    <button
                      type="button"
                      class="signal-help-trigger"
                      :aria-expanded="isSignalHelpOpen('nr', 'rssi')"
                      @click="toggleSignalHelp('nr', 'rssi')">*</button>
                  </span>
                  <span :class="['signal-status', getSignalDisplayStatus('nr', 'rssi', d.nr5g_rssi).className]">
                    {{ getSignalDisplayStatus('nr', 'rssi', d.nr5g_rssi).text }}
                  </span>
                </div>
                <div class="progress-bar">
                  <div
                    class="progress-fill"
                    :class="getSignalDisplayStatus('nr', 'rssi', d.nr5g_rssi).className"
                    :style="{ width: getRssiPercent(d.nr5g_rssi) + '%' }"></div>
                  <span class="progress-text">{{ formatDbm(d.nr5g_rssi) }}</span>
                </div>
                <div v-if="isSignalHelpOpen('nr', 'rssi')" class="signal-help-panel">
                  <div class="signal-help-title">{{ signalHelpMap.rssi.title }}</div>
                  <div class="signal-help-desc">{{ signalHelpMap.rssi.description }}</div>
                  <div class="signal-help-ranges">
                    <div v-for="item in signalHelpMap.rssi.ranges" :key="item.label">
                      <span :class="['signal-help-dot', item.className]"></span>
                      <span>{{ item.label }}</span>
                    </div>
                  </div>
                </div>
              </div>
              <div class="signal-item">
                <span class="label">PCI</span>
                <span class="value">{{ d.nr5g_pci ?? '-' }}</span>
              </div>

              <div class="signal-item" width="100%">
                <span class="label">Cell ID</span>
                <span class="value">{{ d.nr5g_cell_id ?? '-' }}</span>
              </div>
            </div>
          </div>
        </div>

        <!-- NR 5G 载波 -->
        <div class="card"  v-if="networkType === '5G'">
          <div class="card-header">
            <h3 class="hd">
              <img style="width: 24px" :src="NetworkIcon" alt="" />5G 载波信息
            </h3>
            <span class="tag success">
              {{ networkType }}{{ is5GA ? 'A' : '' }}

              ({{ d.nr5g_action_band?.toUpperCase() ?? '-' }}{{
                  formatNrca(d.nrca,'',0,3) != '-' ? ', N' + formatNrca(d.nrca,'',0,3) : '' }}{{
                  formatNrca(d.nrca,'',1,3) != '-' ? ', N' + formatNrca(d.nrca,'',1,3) : '' }})
              </span>
          </div>
          <div class="card-content">
            <div class="signal-grid">
              <table class="mytable" width="100%">
                <tr>
                  <td width="13%"></td>
                  <td width="9%">PCI</td>
                  <td width="11%">频段</td>
                  <td width="16%">频点</td>
                  <td width="11%">带宽</td>
                  <td width="10%">RSRP</td>
                  <td width="10%">RSRQ</td>
                  <td width="10%">SINR</td>
                  <td width="10%">RSSI</td>
                </tr>
                <tr>
                  <td>PCC</td>
                  <td>{{ d.nr5g_pci ?? '-' }}</td>
                  <td>{{ d.nr5g_action_band?.toUpperCase() ?? '-' }}</td>
                  <td>{{ d.nr5g_action_channel ?? '-' }}</td>
                  <td>{{ d.nr5g_bandwidth ? d.nr5g_bandwidth + 'Mhz' : '-' }}</td>
                  <td :class="['dbmstyle', getSignalValueClass('rsrp', d.nr5g_rsrp)]">{{ d.nr5g_rsrp }}</td>
                  <td :class="getSignalValueClass('rsrq', d.nr5g_rsrq)">{{ d.nr5g_rsrq }}</td>
                  <td :class="getSignalValueClass('sinr', d.nr5g_snr)">{{ d.nr5g_snr }}</td>
                  <td :class="['dbmstyle', getSignalValueClass('rssi', d.nr5g_rssi)]">{{ d.nr5g_rssi }}</td>
                </tr>
                <tr>
                  <td>SCC0</td>
                  <td>{{ formatNrca(d.nrca,'',0,1) }}</td>
                  <td>{{ formatNrca(d.nrca,'N',0,3) }}</td>
                  <td>{{ formatNrca(d.nrca,'',0,4) }}</td>
                  <td>
                    {{
                      formatNrca(d.nrca, '', 0, 5) != '-'
                        ? formatNrca(d.nrca, '', 0, 5) + 'Mhz'
                        : '-'
                    }}
                  </td>
                  <td :class="['dbmstyle', getSignalValueClass('rsrp', formatNrca(d.nrca,'',0,7))]">{{ formatNrca(d.nrca,'',0,7) }}</td>
                  <td :class="getSignalValueClass('rsrq', formatNrca(d.nrca,'',0,8))">{{ formatNrca(d.nrca,'',0,8) }}</td>
                  <td :class="getSignalValueClass('sinr', formatNrca(d.nrca,'',0,9))">{{ formatNrca(d.nrca,'',0,9) }}</td>
                  <td :class="['dbmstyle', getSignalValueClass('rssi', formatNrca(d.nrca,'',0,10))]">{{ formatNrca(d.nrca,'',0,10) }}</td>
                </tr>
                <tr>
                  <td>SCC1</td>
                  <td>{{ formatNrca(d.nrca,'',1,1) }}</td>
                  <td>{{ formatNrca(d.nrca,'N',1,3) }}</td>
                  <td>{{ formatNrca(d.nrca,'',1,4) }}</td>
                  <td>
                    {{
                      formatNrca(d.nrca, '', 1, 5) != '-'
                        ? formatNrca(d.nrca, '', 1, 5) + 'Mhz'
                        : '-'
                    }}
                  </td>
                  <td :class="['dbmstyle', getSignalValueClass('rsrp', formatNrca(d.nrca,'',1,7))]">{{ formatNrca(d.nrca,'',1,7) }}</td>
                  <td :class="getSignalValueClass('rsrq', formatNrca(d.nrca,'',1,8))">{{ formatNrca(d.nrca,'',1,8) }}</td>
                  <td :class="getSignalValueClass('sinr', formatNrca(d.nrca,'',1,9))">{{ formatNrca(d.nrca,'',1,9) }}</td>
                  <td :class="['dbmstyle', getSignalValueClass('rssi', formatNrca(d.nrca,'',1,10))]">{{ formatNrca(d.nrca,'',1,10) }}</td>
                </tr>
                <tr>
                  <td>SCC2</td>
                  <td>{{ formatNrca(d.nrca,'',2,1) }}</td>
                  <td>{{ formatNrca(d.nrca,'N',2,3) }}</td>
                  <td>{{ formatNrca(d.nrca,'',2,4) }}</td>
                  <td>
                    {{
                      formatNrca(d.nrca, '', 2, 5) != '-'
                        ? formatNrca(d.nrca, '', 2, 5) + 'Mhz'
                        : '-'
                    }}
                  </td>
                  <td :class="['dbmstyle', getSignalValueClass('rsrp', formatNrca(d.nrca,'',2,7))]">{{ formatNrca(d.nrca,'',2,7) }}</td>
                  <td :class="getSignalValueClass('rsrq', formatNrca(d.nrca,'',2,8))">{{ formatNrca(d.nrca,'',2,8) }}</td>
                  <td :class="getSignalValueClass('sinr', formatNrca(d.nrca,'',2,9))">{{ formatNrca(d.nrca,'',2,9) }}</td>
                  <td :class="['dbmstyle', getSignalValueClass('rssi', formatNrca(d.nrca,'',2,10))]">{{ formatNrca(d.nrca,'',2,10) }}</td>
                </tr>
              </table>
            </div>
          </div>
        </div>

        <!-- LTE 4G 信号卡片 -->
        <div class="card" v-if="networkType === '4G'">
          <div class="card-header">
            <h3 class="hd">
              <img style="width: 24px" :src="NetworkIcon" alt="" />4G 信号
            </h3>
            <div class="card-tags">
              <span :class="['tag', 'conn-status', connectStatusTag.className]">{{ connectStatusTag.text }}</span>
              <span :class="['tag', getNetworkSignalStatus('lte').className]">
                信号{{ getNetworkSignalStatus('lte').text }}
              </span>
            </div>
          </div>
          <div class="card-content">
            <div class="signal-grid">

              <div class="signal-item">
                <div class="signal-label-row">
                  <span class="signal-label-help">
                    <span class="label">RSRP</span>
                    <button
                      type="button"
                      class="signal-help-trigger"
                      :aria-expanded="isSignalHelpOpen('lte', 'rsrp')"
                      @click="toggleSignalHelp('lte', 'rsrp')">*</button>
                  </span>
                  <span :class="['signal-status', getSignalDisplayStatus('lte', 'rsrp', d.lte_rsrp).className]">
                    {{ getSignalDisplayStatus('lte', 'rsrp', d.lte_rsrp).text }}
                  </span>
                </div>
                <div class="progress-bar">
                  <div
                    class="progress-fill"
                    :class="getSignalDisplayStatus('lte', 'rsrp', d.lte_rsrp).className"
                    :style="{ width: getRsrpPercent(d.lte_rsrp) + '%' }"></div>
                  <span class="progress-text">{{ formatDbm(d.lte_rsrp) }}</span>
                </div>
                <div v-if="isSignalHelpOpen('lte', 'rsrp')" class="signal-help-panel">
                  <div class="signal-help-title">{{ signalHelpMap.rsrp.title }}</div>
                  <div class="signal-help-desc">{{ signalHelpMap.rsrp.description }}</div>
                  <div class="signal-help-ranges">
                    <div v-for="item in signalHelpMap.rsrp.ranges" :key="item.label">
                      <span :class="['signal-help-dot', item.className]"></span>
                      <span>{{ item.label }}</span>
                    </div>
                  </div>
                </div>
              </div>
              <div class="signal-item">
                <div class="signal-label-row">
                  <span class="signal-label-help">
                    <span class="label">RSRQ</span>
                    <button
                      type="button"
                      class="signal-help-trigger"
                      :aria-expanded="isSignalHelpOpen('lte', 'rsrq')"
                      @click="toggleSignalHelp('lte', 'rsrq')">*</button>
                  </span>
                  <span :class="['signal-status', getSignalDisplayStatus('lte', 'rsrq', d.lte_rsrq).className]">
                    {{ getSignalDisplayStatus('lte', 'rsrq', d.lte_rsrq).text }}
                  </span>
                </div>
                <div class="progress-bar">
                  <div
                    class="progress-fill"
                    :class="getSignalDisplayStatus('lte', 'rsrq', d.lte_rsrq).className"
                    :style="{ width: getRsrqPercent(d.lte_rsrq) + '%' }"></div>
                  <span class="progress-text">{{ formatDb(d.lte_rsrq) }}</span>
                </div>
                <div v-if="isSignalHelpOpen('lte', 'rsrq')" class="signal-help-panel">
                  <div class="signal-help-title">{{ signalHelpMap.rsrq.title }}</div>
                  <div class="signal-help-desc">{{ signalHelpMap.rsrq.description }}</div>
                  <div class="signal-help-ranges">
                    <div v-for="item in signalHelpMap.rsrq.ranges" :key="item.label">
                      <span :class="['signal-help-dot', item.className]"></span>
                      <span>{{ item.label }}</span>
                    </div>
                  </div>
                </div>
              </div>
              <div class="signal-item">
                <div class="signal-label-row">
                  <span class="signal-label-help">
                    <span class="label">SINR</span>
                    <button
                      type="button"
                      class="signal-help-trigger"
                      :aria-expanded="isSignalHelpOpen('lte', 'sinr')"
                      @click="toggleSignalHelp('lte', 'sinr')">*</button>
                  </span>
                  <span :class="['signal-status', getSignalDisplayStatus('lte', 'sinr', d.lte_snr).className]">
                    {{ getSignalDisplayStatus('lte', 'sinr', d.lte_snr).text }}
                  </span>
                </div>
                <div class="progress-bar">
                  <div
                    class="progress-fill"
                    :class="getSignalDisplayStatus('lte', 'sinr', d.lte_snr).className"
                    :style="{ width: getSnrPercent(d.lte_snr) + '%' }"></div>
                  <span class="progress-text">{{ formatSnr(d.lte_snr) }}</span>
                </div>
                <div v-if="isSignalHelpOpen('lte', 'sinr')" class="signal-help-panel">
                  <div class="signal-help-title">{{ signalHelpMap.sinr.title }}</div>
                  <div class="signal-help-desc">{{ signalHelpMap.sinr.description }}</div>
                  <div class="signal-help-ranges">
                    <div v-for="item in signalHelpMap.sinr.ranges" :key="item.label">
                      <span :class="['signal-help-dot', item.className]"></span>
                      <span>{{ item.label }}</span>
                    </div>
                  </div>
                </div>
              </div>
              <div class="signal-item">
                <div class="signal-label-row">
                  <span class="signal-label-help">
                    <span class="label">RSSI</span>
                    <button
                      type="button"
                      class="signal-help-trigger"
                      :aria-expanded="isSignalHelpOpen('lte', 'rssi')"
                      @click="toggleSignalHelp('lte', 'rssi')">*</button>
                  </span>
                  <span :class="['signal-status', getSignalDisplayStatus('lte', 'rssi', d.lte_rssi).className]">
                    {{ getSignalDisplayStatus('lte', 'rssi', d.lte_rssi).text }}
                  </span>
                </div>
                <div class="progress-bar">
                  <div
                    class="progress-fill"
                    :class="getSignalDisplayStatus('lte', 'rssi', d.lte_rssi).className"
                    :style="{ width: getRssiPercent(d.lte_rssi) + '%' }"></div>
                  <span class="progress-text">{{ formatDbm(d.lte_rssi) }}</span>
                </div>
                <div v-if="isSignalHelpOpen('lte', 'rssi')" class="signal-help-panel">
                  <div class="signal-help-title">{{ signalHelpMap.rssi.title }}</div>
                  <div class="signal-help-desc">{{ signalHelpMap.rssi.description }}</div>
                  <div class="signal-help-ranges">
                    <div v-for="item in signalHelpMap.rssi.ranges" :key="item.label">
                      <span :class="['signal-help-dot', item.className]"></span>
                      <span>{{ item.label }}</span>
                    </div>
                  </div>
                </div>
              </div>
              <div class="signal-item">
                <span class="label">PCI</span>
                <span class="value">{{ d.lte_pci ?? '-' }}</span>
              </div>
              <div class="signal-item">
                <span class="label">Cell ID</span>
                <span class="value">{{ d.cell_id ?? '-' }}</span>
              </div>
            </div>
          </div>
        </div>

        <!-- LTE 4G 载波 -->
        <div class="card" v-if="networkType === '4G'">
          <div class="card-header">
            <h3 class="hd">
              <img style="width: 24px" :src="NetworkIcon" alt="" />4G 载波信息
            </h3>
            <span class="tag success">
              {{ networkType }}{{ is5GA ? '+' : '' }}
              ({{ formatNrca(d.lteca,'B',0,1) }}{{
                  formatNrca(d.lteca,'',1,1) != '-' ? ', B' + formatNrca(d.lteca,'',1,1) : '' }}{{
                  formatNrca(d.lteca,'',2,1) != '-' ? ', B' + formatNrca(d.lteca,'',2,1) : '' }}{{
                  formatNrca(d.lteca,'',3,1) != '-' ? ', B' + formatNrca(d.lteca,'',3,1) : '' }})
            </span>
          </div>
          <div class="card-content">
            <div class="signal-grid">
              <table class="mytable" width="100%">
                <tr>
                  <td width="13%"></td>
                  <td width="9%">PCI</td>
                  <td width="11%">频段</td>
                  <td width="16%">信道</td>
                  <td width="11%">带宽</td>
                  <td width="10%">RSRP</td>
                  <td width="10%">RSRQ</td>
                  <td width="10%">SINR</td>
                  <td width="10%">RSSI</td>
                </tr>
                <tr>
                  <td>PCC</td>
                  <td>{{ d.lte_pci ?? '-' }}</td>
                  <td>{{ formatNrca(d.lteca,'B',0,1) }}</td>
                  <td>{{ d.wan_active_channel ?? '-' }}</td>
                  <td>
                    {{
                      formatNrca(d.lteca, '', 0, 4) != '-'
                        ? formatNrca(d.lteca, '', 0, 4) + 'Mhz'
                        : '-'
                    }}
                  </td>
                  <td :class="['dbmstyle', getSignalValueClass('rsrp', d.lte_rsrp)]">{{ d.lte_rsrp }}</td>
                  <td :class="getSignalValueClass('rsrq', d.lte_rsrq)">{{ d.lte_rsrq }}</td>
                  <td :class="getSignalValueClass('sinr', d.lte_snr)">{{ d.lte_snr }}</td>
                  <td :class="['dbmstyle', getSignalValueClass('rssi', d.lte_rssi)]">{{ d.lte_rssi }}</td>
                </tr>
                <tr>
                  <td>SCC0</td>
                  <td>{{ formatNrca(d.lteca,'',1,0) }}</td>
                  <td>{{ formatNrca(d.lteca,'B',1,1) }}</td>
                  <td>{{ formatNrca(d.lteca,'',1,3) }}</td>
                  <td>{{
                      formatNrca(d.lteca, '', 1, 4) != '-'
                        ? formatNrca(d.lteca, '', 1, 4) + 'Mhz'
                        : '-'
                    }}
                  </td>
                  <td :class="['dbmstyle', getSignalValueClass('rsrp', formatNrca(d.ltecasig,'',0,0))]">{{ formatNrca(d.ltecasig,'',0,0) }}</td>
                  <td :class="getSignalValueClass('rsrq', formatNrca(d.ltecasig,'',0,1))">{{ formatNrca(d.ltecasig,'',0,1) }}</td>
                  <td :class="getSignalValueClass('sinr', formatNrca(d.ltecasig,'',0,2))">{{ formatNrca(d.ltecasig,'',0,2) }}</td>
                  <td :class="['dbmstyle', getSignalValueClass('rssi', formatNrca(d.ltecasig,'',0,3))]">{{ formatNrca(d.ltecasig,'',0,3) }}</td>
                </tr>
                <tr>
                  <td>SCC1</td>
                  <td>{{ formatNrca(d.lteca,'',2,0) }}</td>
                  <td>{{ formatNrca(d.lteca,'B',2,1) }}</td>
                  <td>{{ formatNrca(d.lteca,'',2,3) }}</td>
                  <td>{{
                      formatNrca(d.lteca, '', 2, 4) != '-'
                        ? formatNrca(d.lteca, '', 2, 4) + 'Mhz'
                        : '-'
                    }}
                  </td>
                  <td :class="['dbmstyle', getSignalValueClass('rsrp', formatNrca(d.ltecasig,'',1,0))]">{{ formatNrca(d.ltecasig,'',1,0) }}</td>
                  <td :class="getSignalValueClass('rsrq', formatNrca(d.ltecasig,'',1,1))">{{ formatNrca(d.ltecasig,'',1,1) }}</td>
                  <td :class="getSignalValueClass('sinr', formatNrca(d.ltecasig,'',1,2))">{{ formatNrca(d.ltecasig,'',1,2) }}</td>
                  <td :class="['dbmstyle', getSignalValueClass('rssi', formatNrca(d.ltecasig,'',1,3))]">{{ formatNrca(d.ltecasig,'',1,3) }}</td>
                </tr>
                <tr>
                  <td>SCC2</td>
                  <td>{{ formatNrca(d.lteca,'',3,0) }}</td>
                  <td>{{ formatNrca(d.lteca,'B',3,1) }}</td>
                  <td>{{ formatNrca(d.lteca,'',3,3) }}</td>
                  <td>{{
                      formatNrca(d.lteca, '', 3, 4) != '-'
                        ? formatNrca(d.lteca, '', 3, 4) + 'Mhz'
                        : '-'
                    }}
                  </td>
                  <td :class="['dbmstyle', getSignalValueClass('rsrp', formatNrca(d.ltecasig,'',2,0))]">{{ formatNrca(d.ltecasig,'',2,0) }}</td>
                  <td :class="getSignalValueClass('rsrq', formatNrca(d.ltecasig,'',2,1))">{{ formatNrca(d.ltecasig,'',2,1) }}</td>
                  <td :class="getSignalValueClass('sinr', formatNrca(d.ltecasig,'',2,2))">{{ formatNrca(d.ltecasig,'',2,2) }}</td>
                  <td :class="['dbmstyle', getSignalValueClass('rssi', formatNrca(d.ltecasig,'',2,3))]">{{ formatNrca(d.ltecasig,'',2,3) }}</td>
                </tr>
                <tr>
                  <td>SCC3</td>
                  <td>{{ formatNrca(d.lteca,'',4,0) }}</td>
                  <td>{{ formatNrca(d.lteca,'B',4,1) }}</td>
                  <td>{{ formatNrca(d.lteca,'',4,3) }}</td>
                  <td>{{
                      formatNrca(d.lteca, '', 4, 4) != '-'
                        ? formatNrca(d.lteca, '', 4, 4) + 'Mhz'
                        : '-'
                    }}
                  </td>
                  <td :class="['dbmstyle', getSignalValueClass('rsrp', formatNrca(d.ltecasig,'',4,0))]">{{ formatNrca(d.ltecasig,'',4,0) }}</td>
                  <td :class="getSignalValueClass('rsrq', formatNrca(d.ltecasig,'',4,1))">{{ formatNrca(d.ltecasig,'',4,1) }}</td>
                  <td :class="getSignalValueClass('sinr', formatNrca(d.ltecasig,'',4,2))">{{ formatNrca(d.ltecasig,'',4,2) }}</td>
                  <td :class="['dbmstyle', getSignalValueClass('rssi', formatNrca(d.ltecasig,'',4,3))]">{{ formatNrca(d.ltecasig,'',4,3) }}</td>
                </tr>
              </table>
            </div>
          </div>
        </div>
      </div>
      

      <!-- 设备信息卡片 -->
      <div class="card device-info-card">
        <div class="card-header">
          <h3 class="hd">
            <img style="width: 24px" :src="DashboardIcon" alt="" />设备信息
          </h3>
        </div>
        <div class="card-content">
          <div class="device-stats">

            <div class="device-item">
              <div class="health-card cpu-health-card">
                <div class="health-title">CPU 负载</div>

                <div class="cpu-health-layout">
                  <div class="cpu-pie-box">
                    <div class="cpu-pie" :style="cpuPieStyle">
                      <div class="cpu-pie-inner">
                        <div class="cpu-pie-value">{{ totalCpuLoad.toFixed(0) }}%</div>
                      </div>
                    </div>
                  </div>

                  <div class="cpu-core-grid">
                    <div
                      class="cpu-core-card"
                      v-for="item in cpuCoreLoads"
                      :key="item.name"
                    >
                      <div class="cpu-core-header">
                        <!-- <span class="cpu-core-name">{{ item.name }}</span> -->
                        <span class="cpu-core-value">{{ item.value.toFixed(0) }}%</span>
                      </div>

                      <div class="cpu-core-bar">
                        <div
                          class="cpu-core-fill"
                          :style="{ width: item.value + '%' }"
                        ></div>
                      </div>
                    </div>
                  </div>
                </div>
              </div>
            </div>


            <div class="device-item">
              <div class="health-card temp-health-card">
                <div class="health-title">温度状态</div>

                <div class="temp-gauges temp-gauges-wide">
                  <div class="temp-gauge">
                    <div
                      class="temp-ring"
                      :class="getTempClass(cpuTemp.cpuss_temp)"
                      :style="{ '--percent': getTempPercent(cpuTemp.cpuss_temp) + '%' }"
                    >
                      <div class="temp-ring-inner">
                        <strong>{{ cpuTemp.cpuss_temp || '-' }}°</strong>
                        <span>CPU</span>
                      </div>
                    </div>
                    <div class="temp-state" :class="getTempClass(cpuTemp.cpuss_temp)">
                      {{ getTempText(cpuTemp.cpuss_temp) }}
                    </div>
                  </div>

                  <div class="temp-chart">
                    <div class="temp-chart-head">
                      <span>温度趋势</span>
                      <span v-if="cpuTempChart.max > 0" class="temp-chart-peak">
                        峰值 {{ cpuTempChart.max.toFixed(1) }}°C
                        <span style="margin-left:8px;color:rgba(255,255,255,0.35);">均 {{ cpuTempChart.avg.toFixed(1) }}°C</span>
                        <span style="margin-left:8px;color:rgba(255,255,255,0.35);">低 {{ cpuTempChart.min.toFixed(1) }}°C</span>
                      </span>
                    </div>
                    <div class="temp-chart-plot">
                      <div class="temp-ylabels">
                        <span v-for="g in cpuTempChart.ygrid" :key="'tyl-' + g.y" :style="{ top: g.y + 'px' }">{{ g.label }}</span>
                      </div>
                      <div class="temp-main">
                        <svg class="temp-chart-svg" :viewBox="`0 0 ${TEMP_CHART_W} ${TEMP_CHART_H}`" preserveAspectRatio="none">
                          <g class="temp-grid">
                            <line v-for="g in cpuTempChart.xgrid" :key="'tvx-' + g.x" :x1="g.x" y1="0" :x2="g.x" :y2="TEMP_CHART_H" />
                            <line v-for="g in cpuTempChart.ygrid" :key="'thy-' + g.y" x1="0" :y1="g.y" :x2="TEMP_CHART_W" :y2="TEMP_CHART_H" />
                          </g>
                          <polyline v-if="cpuTempChart.area" :points="cpuTempChart.area" class="temp-area" />
                          <polyline :points="cpuTempChart.points" class="temp-line" vector-effect="non-scaling-stroke" />
                        </svg>
                        <div class="temp-xlabels">
                          <span v-for="g in cpuTempChart.xgrid" :key="'txl-' + g.x" :style="{ left: g.xPct + '%' }">{{ g.label }}</span>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>
              </div>
            </div>

            <div class="device-item">
              <div class="health-card memory-health-card">
                <div class="health-title">内存使用</div>

                <div class="memory-big">
                  {{
                    formatMemoryPercent(
                      ((deviceInfo.meminfo?.total as any) || 0) -
                        ((deviceInfo.meminfo?.avaliable as any) || 0),
                      (deviceInfo.meminfo?.total as any) || 1
                    )
                  }}%
                </div>

                <div class="memory-detail">
                  {{
                    formatMemory(
                      ((deviceInfo.meminfo?.total || 0) as any) -
                        ((deviceInfo.meminfo?.avaliable as any) || 0)
                    )
                  }}
                  <span>/ {{ formatMemory((deviceInfo.meminfo?.total as any) || 0) }}</span>
                </div>

                <div class="memory-stack">
                  <div
                    class="memory-stack-fill"
                    :style="{
                      width:
                        formatMemoryPercent(
                          ((deviceInfo.meminfo?.total as any) || 0) -
                            ((deviceInfo.meminfo?.avaliable as any) || 0),
                          (deviceInfo.meminfo?.total as any) || 1
                        ) + '%',
                    }"
                  ></div>
                </div>

                <div class="memory-caption">已用 / 总量</div>
              </div>
            </div>

          </div>
        </div>
      </div>

      <!-- 网络信息卡片 -->
      <div class="card">
        <div class="card-header">
          <h3 class="hd">
            <img style="width: 24px" :src="InternetIcon" alt="" />网络信息
          </h3>
        </div>
        <div class="card-content">
          <div class="info-grid">
            <div class="info-item">
                <span class="label">运营商</span>
                <span class="value">{{ netWorkProvider }}</span>
            </div>
            <div class="info-item">
                <span class="label">QCI</span>
                <span class="value">{{ netAmbr.qci2 || netAmbr.qci1 }}</span>
            </div>
            

            <div class="info-item">
              <span class="label">网络类型</span>
              <span class="value">{{ networkType }}{{ is5GA ? 'A' : '' }}</span>
            </div>

            <div class="info-item">
              <span class="label">签约速率</span>
              <span class="value">⬇️ {{ netAmbr.dl.value }} {{ formatSpeedUnit(netAmbr.dl.unit) }} 
               ⬆️ {{ netAmbr.ul.value }} {{ formatSpeedUnit(netAmbr.dl.unit) }}</span>
            </div>

            <div class="info-item">
              <span class="label">信号强度</span>
              <div :class="['signal-bars', signalLevelClass]">
                <div
                  v-for="n in 5"
                  :key="n"
                  :class="['bar', { active: n <= signalBars }]"></div>
              </div>
            </div>
            <div class="info-item">
              <span class="label">接入设备</span>
              <span class="value">
                <button class="device-count-link" @click="openDeviceDialog">无线: {{ lanUserList?.wireless_num || '0' }}</button>
                &nbsp;/&nbsp;
                <button class="device-count-link" @click="openDeviceDialog">有线: {{ lanUserList?.lan_num || '0' }}</button>
              </span>
            </div>
            <div class="info-item">
              <span class="label">主载波</span>
              <span class="value">{{
                d.wan_active_band?.toUpperCase() || '-'
              }}</span>
            </div>
            <div class="info-item">
              <span class="label">当前载波</span>
              <span class="value"
                >{{
                  d.wan_active_band?.toUpperCase()
                    ? d.wan_active_band.toUpperCase() + ', '
                    : ''
                }}{{ currentActiveBands || '-' }}</span
              >
            </div>
            <div class="info-item">
              <span class="label">频道</span>
              <span class="value">{{ d.nr5g_action_channel ?? '-' }}</span>
            </div>
            <div class="info-item">
              <span class="label">带宽</span>
              <span class="value">{{
                d.nr5g_bandwidth ? d.nr5g_bandwidth + ' Mhz' : '-'
              }}</span>
            </div>
            <div class="info-item">
              <span class="label">ICCID</span>
              <span class="value">{{ simInfo2.sim_iccid ?? '-' }}</span>
            </div>
            <div class="info-item">
              <span class="label">SIM 卡号</span>
              <span class="value">{{simInfo?.values?.msisdn ?? '-'}}</span>
            </div>
            <div class="info-item">
              <span class="label">IMSI</span>
              <span class="value">{{ simInfo2.sim_imsi ?? '-' }}</span>
            </div>
            <div class="info-item">
              <span class="label">IMEI</span>
              <span class="value">{{ simInfo?.values?.imei ?? '-' }}</span>
            </div>

            <div class="info-item">
              <span class="label">Modem MSN</span>
              <span class="value">{{ simInfo?.values?.modem_msn ?? '-' }}</span>
            </div>
            <div class="info-item">
              <span class="label">系统版本</span>
              <span class="value">{{
                sysVersion?.wa_inner_version ?? '-'
              }}</span>
            </div>
          </div>
        </div>
      </div>

      <!-- 流量统计卡片 -->
      <div class="card">
        <div class="card-header">
          <h3 class="hd">
            <img style="width: 24px" :src="ChartIcon" alt="" />流量统计
          </h3>
        </div>
        <div class="card-content">
          <div class="traffic-stats">
            <div class="traffic-item">
              <div class="traffic-label">上传速度</div>
              <div class="traffic-value upload">
                {{ formatSpeed(trafficData.real_tx_speed) }}
              </div>
            </div>
            <div class="traffic-item">
              <div class="traffic-label">下载速度</div>
              <div class="traffic-value download">
                {{ formatSpeed(trafficData.real_rx_speed) }}
              </div>
            </div>
            <div class="traffic-item">
              <div class="traffic-label">上传用量</div>
              <div class="traffic-value" style="font-size: 12px">
                <!-- {{ formatBytes(trafficData.real_tx_bytes) }} -->
                <div>当日：{{ formatBytes(trafficData.day_tx_bytes) }}</div>
                <div>本月：{{ formatBytes(trafficData.month_tx_bytes) }}</div>
              </div>
            </div>
            <div class="traffic-item">
              <div class="traffic-label">下载用量</div>
              <div class="traffic-value"></div>
              <div class="traffic-value" style="font-size: 12px">
                <!-- {{ formatBytes(trafficData.real_rx_bytes) }} -->
                <div>当日：{{ formatBytes(trafficData.day_rx_bytes) }}</div>
                <div>本月：{{ formatBytes(trafficData.month_rx_bytes) }}</div>
              </div>
            </div>
            <div class="traffic-item">
              <div class="traffic-label">总上传</div>
              <div class="traffic-value">
                {{ formatBytes(trafficData.total_tx_bytes as any) }}
              </div>
            </div>
            <div class="traffic-item">
              <div class="traffic-label">总下载</div>
              <div class="traffic-value">
                {{ formatBytes(trafficData.total_rx_bytes as any) }}
              </div>
            </div>
            <div class="traffic-item">
              <div class="traffic-label">最大上传速度</div>
              <div class="traffic-value">
                {{ formatSpeed(trafficData.real_max_tx_speed) }}
              </div>
            </div>
            <div class="traffic-item">
              <div class="traffic-label">最大下载速度</div>
              <div class="traffic-value">
                {{ formatSpeed(trafficData.real_max_rx_speed) }}
              </div>
            </div>
          </div>

          <!-- 每日流量记录（程序独立统计，与设备自带流量统计互不影响） -->
          <div class="traffic-daily">
            <div class="traffic-daily-header">
              <span class="traffic-daily-title">每日流量记录</span>
              <span class="traffic-daily-sub">
                {{ trafficDaily.interface ? `独立统计 · ${trafficDaily.interface}` : '独立统计 · 等待采样' }}
              </span>
            </div>
            <div class="traffic-daily-summary">
              <div class="traffic-daily-summary-item">
                <span>今日上传</span>
                <b class="upload">{{ formatTrafficBytes(trafficDaily.today.tx) }}</b>
              </div>
              <div class="traffic-daily-summary-item">
                <span>今日下载</span>
                <b class="download">{{ formatTrafficBytes(trafficDaily.today.rx) }}</b>
              </div>
              <div class="traffic-daily-summary-item">
                <span>今日合计</span>
                <b>{{ formatTrafficBytes(trafficDaily.today.tx + trafficDaily.today.rx) }}</b>
              </div>
            </div>
            <div class="traffic-daily-table">
              <div class="traffic-daily-row traffic-daily-row-head">
                <span>日期</span>
                <span>上传</span>
                <span>下载</span>
                <span>合计</span>
              </div>
              <div
                v-for="row in trafficDailyRows"
                :key="row.date"
                class="traffic-daily-row"
              >
                <span>{{ row.date }}</span>
                <span class="upload">{{ formatTrafficBytes(row.tx) }}</span>
                <span class="download">{{ formatTrafficBytes(row.rx) }}</span>
                <span>{{ formatTrafficBytes(row.tx + row.rx) }}</span>
              </div>
              <div v-if="trafficDailyRows.length === 0" class="traffic-daily-empty">
                暂无记录，采样开始后将按天累计
              </div>
            </div>
          </div>
        </div>
      </div>

            <!-- 接口状态卡片 -->
      <div class="card">
        <div class="card-header">
          <h3 class="hd">
            <img style="width: 24px" :src="InterfaceIcon" alt="" />接口状态
          </h3>
        </div>
        <div class="card-content">
          <div class="interface-grid">

            <div class="interface-section" v-if="wwanInfo?.ipv4_address">
              <h4>WAN IPv4</h4>
              <div class="info-grid-compact">
                <div class="info-item">
                  <span class="label">IP 地址</span>
                  <span class="value">{{ wwanInfo?.ipv4_address || '-' }}</span>
                </div>
                <div class="info-item">
                  <span class="label">网关</span>
                  <span class="value">{{ wwanInfo?.ipv4_gateway || '-' }}</span>
                </div>
                <div class="info-item">
                  <span class="label">DNS 服务器</span>
                  <span class="value">{{
                    wanData['dns-server']?.join('\n') || '-'
                  }}</span>
                </div>
                <div class="info-item">
                  <span class="label">运行时间</span>
                  <span class="value">{{ formatUptime(wanData.uptime) }}</span>
                </div>
              </div>
            </div>

            <div class="interface-section" v-if="wwanInfo?.ipv6_address !== '0'">
              <h4>WAN IPv6</h4>
              <div class="info-grid-compact">
                <div class="info-item">
                  <span class="label">IPv6 地址</span>
                  <span class="value">{{ wwanInfo?.ipv6_address || '-' }}</span>
                </div>
                <div class="info-item">
                  <span class="label">网关</span>
                  <span class="value">{{ wwanInfo?.ipv6_gateway || '-' }}</span>
                </div>
                <div class="info-item">
                  <span class="label">DNS 服务器</span>
                  <span class="value">{{
                    wan6Data['dns-server']?.join('\n') || '-'
                  }}</span>
                </div>
                <div class="info-item">
                  <span class="label">运行时间</span>
                  <span class="value">{{ formatUptime(wan6Data.uptime) }}</span>
                </div>
              </div>
            </div>
            
            <div class="interface-section" v-if="lanData?.ipv4_address">
              <h4>LAN 接口</h4>
              <div class="info-grid-compact">
                <div class="info-item">
                  <span class="label">IP 地址</span>
                  <span class="value">{{
                    lanData.ipv4_address?.[0]?.address || '-'
                  }}</span>
                </div>
                <div class="info-item">
                  <span class="label">网关</span>
                  <span class="value">{{
                    lanData.route?.[0]?.nexthop || '-'
                  }}</span>
                </div>
                <div class="info-item">
                  <span class="label">DNS 服务器</span>
                  <span class="value">{{
                    lanData['dns-server']?.join('\n') || '-'
                  }}</span>
                </div>
                <div class="info-item">
                  <span class="label">运行时间</span>
                  <span class="value">{{ formatUptime(lanData.uptime) }}</span>
                </div>
              </div>
            </div>

          </div>
        </div>
      </div>

    </div>

    <!-- 空状态 -->
    <div v-else class="empty">
      <div class="empty-icon">📱</div>
      <h3>暂无数据</h3>
      <p>请点击刷新按钮获取设备信息</p>
    </div>
    </div>
  </div>

  <!-- ───────── 修复系统时间弹窗 ───────── -->
  <el-dialog
    v-model="fixTimeDialogVisible"
    title="修复系统时间"
    width="min(480px, 92vw)"
    :close-on-click-modal="false"
    class="wireless-dialog">
    <div class="ft-desc">
      中兴固件常把系统时钟拨快 <b>8 小时</b>，导致底层 UTC 错乱、HTTPS 证书校验失败。
      点击下方按钮，从网络（明文 HTTP，不受时钟影响）取真实 UTC 并校正。
    </div>
    <div class="ft-device-info">{{ fixTimeDeviceInfo }}</div>
    <pre v-if="fixTimeLog" class="ft-log">{{ fixTimeLog }}</pre>
    <div class="ft-actions">
      <el-button type="primary" :loading="fixTimeLoading" :disabled="fixTimeLoading" @click="doFixTime" style="flex:1;">立即校正时间</el-button>
      <el-button :loading="fixTimeRefreshLoading" @click="refreshDeviceTime" style="flex:1;">刷新当前时间</el-button>
    </div>
    <div class="ft-note">
      注：同时做两件事 — ① 把底层 epoch 校正为真实 UTC（HTTPS/passwall 靠它）；
      ② 安装 Asia/Shanghai 时区文件并重启时间守护进程，让中兴页面显示恢复北京时间。
      系统时钟保持 UTC、显示走 UTC+8，互不冲突。设置已写入 /etc 持久化，重启仍生效。
    </div>
  </el-dialog>



  <!-- ───────── Mihomo 管理弹窗 ───────── -->
  <el-dialog
    v-model="mmDialogVisible"
    title="Mihomo 代理管理"
    width="min(760px, 96vw)"
    :close-on-click-modal="true"
    destroy-on-close
    class="mm-dialog">

    <el-tabs v-model="mmActiveTab" type="border-card" class="mm-tabs">

      <!-- ── Tab 1: 总览 ── -->
      <el-tab-pane label="总览" name="overview">
        <!-- 状态卡片 -->
        <div class="mh-status-card">
          <div class="mh-status-row">
            <el-tag :type="mmStatus.running ? 'success' : 'info'" size="large" effect="dark">
              {{ mmStatus.running ? '● 运行中' : '○ 已停止' }}
            </el-tag>
            <span v-if="mmStatus.running" class="mh-meta">PID {{ mmStatus.pid }}</span>
            <span v-if="mmStatus.running && mmStatus.start_time" class="mh-meta">启动于 {{ mmStatus.start_time }}</span>
            <span class="mh-meta mh-dir">路径: {{ mmStatus.mihomo_dir }}</span>
          </div>
          <div class="mh-info-grid">
            <div class="mh-info-item">
              <span class="mh-info-label">内核版本</span>
              <span class="mh-info-value">{{ mmStatus.binary_version || '未知' }}</span>
            </div>
            <div class="mh-info-item">
              <span class="mh-info-label">API 状态</span>
              <el-tag v-if="mmStatus.running" :type="mmStatus.api_reachable ? 'success' : 'warning'" size="small">
                {{ mmStatus.api_reachable ? '正常' : '异常' }}
              </el-tag>
              <span v-else class="mh-info-value">—</span>
            </div>
            <div class="mh-info-item">
              <span class="mh-info-label">API 版本</span>
              <span class="mh-info-value">{{ mmStatus.api_version || '—' }}</span>
            </div>
            <div class="mh-info-item">
              <span class="mh-info-label">控制面板</span>
              <a
                v-if="mmStatus.api_version"
                :href="'http://' + mmStatus.external_controller"
                target="_blank"
                class="mh-info-value"
              >
                {{ mmStatus.external_controller }}
              </a>
              <span v-else class="mh-info-value">—</span>
              
            </div>
          </div>
        </div>

        <!-- 控制按钮 -->
        <div class="mh-control-row">
          <el-button-group>
            <el-button type="success" :loading="mmControlling==='start'" @click="mmControl('start')">启动</el-button>
            <el-button type="warning" :loading="mmControlling==='restart'" @click="mmControl('restart')">重启</el-button>
            <el-button type="danger" :loading="mmControlling==='stop'" @click="mmControl('stop')">停止</el-button>
            <el-button :loading="mmControlling==='reload-ipset'" @click="mmControl('reload-ipset')">重载 ipset</el-button>
          </el-button-group>
          <el-button :icon="RefreshIcon" @click="loadMmStatus" :loading="mmLoadingStatus">刷新</el-button>
        </div>
        <transition name="el-fade-in">
          <pre v-if="mmControlOutput" ref="mmControlOutputEl" class="mh-output">{{ mmControlOutput }}</pre>
        </transition>

        <!-- 开机自启 -->
        <div v-if="mmStatus.binary_version" class="mh-autostart-row">
          <span class="mh-info-label">开机自启</span>
          <el-switch
              v-model="mmStatus.autostart_enabled"
              :loading="mmAutostartChanging"
              active-text="已开启"
              inactive-text="已关闭"
              @change="(v: boolean) => setMmAutostart(v)"
            />
          <span class="mh-meta">webssh 启动时自动运行 mihomo</span>
        </div>
      </el-tab-pane>

      <!-- ── Tab 2: 数据更新 ── -->
      <el-tab-pane label="数据更新" name="data">
        <div class="mh-data-header">
          <div class="mh-version-row">
            <span v-if="mmVersionInfo.remote_version" class="mh-meta">
              远端：{{ mmVersionInfo.remote_version }}&nbsp;|&nbsp;本地：{{ mmStatus.local_version || '未知' }}
            </span>
            <el-tag v-if="mmVersionInfo.has_update" type="warning" size="small">有更新</el-tag>
            <el-tag v-else-if="mmVersionInfo.remote_version && !mmVersionInfo.has_update" type="success" size="small">已最新</el-tag>
          </div>
          <div style="display:flex;gap:6px;flex-wrap:wrap">
            <el-button size="small" @click="checkMmVersion" :loading="mmCheckingVersion">检查更新</el-button>
            <el-button size="small" type="primary"
              :loading="mmUpdateStatus.state==='downloading'"
              :disabled="mmUpdateStatus.state==='downloading'"
              @click="startMmUpdate">一键更新</el-button>
            <el-button v-if="mmUpdateStatus.state==='downloading'" size="small" type="danger" @click="cancelMmUpdate">取消</el-button>
          </div>
        </div>

        <div v-if="['downloading','done','failed','canceled'].includes(mmUpdateStatus.state)" class="mh-progress-area">
          <div style="display:flex;align-items:center;gap:8px;margin-bottom:6px">
            <el-tag :type="mmUpdateTagType" size="small">{{ mmUpdateLabel }}</el-tag>
            <span style="font-size:12px;color:#606266">{{ mmUpdateStatus.msg }}</span>
          </div>
          <el-progress
            v-if="mmUpdateStatus.state==='downloading'"
            :percentage="mmUpdateStatus.percent"
            :format="() => `${mmUpdateStatus.percent}%  ${mmUpdateStatus.file_name} [${mmUpdateStatus.file_index}/${mmUpdateStatus.file_total}]`"
            striped striped-flow :duration="10" />
        </div>

        <div class="mh-table-wrap">
          <el-table :data="mmStatus.files" size="small" style="width:100%;margin-top:10px">
            <el-table-column prop="name" label="文件" width="140" />
            <el-table-column prop="desc" label="说明" min-width="80" />
            <el-table-column label="状态" width="64">
              <template #default="scope">
                <el-tag :type="scope.row.exists ? 'success' : 'danger'" size="small">{{ scope.row.exists ? '存在' : '缺失' }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column label="大小" width="76">
              <template #default="scope">{{ scope.row.exists ? formatMmSize(scope.row.size) : '—' }}</template>
            </el-table-column>
            <el-table-column label="修改时间" width="150" class-name="mh-col-time">
              <template #default="scope">
                <span style="font-size:12px">{{ scope.row.exists ? scope.row.mod_time : '—' }}</span>
              </template>
            </el-table-column>
          </el-table>
        </div>
      </el-tab-pane>

      <!-- ── Tab 3: 配置文件 ── -->
      <el-tab-pane label="配置文件" name="config">
        <div class="mh-config-toolbar">
          <span class="mh-meta">{{ mmStatus.mihomo_dir }}/config.yaml</span>
          <div style="display:flex;gap:6px">
            <el-button size="small" :icon="RefreshIcon" @click="loadMmConfig" :loading="mmConfigLoading">重新加载</el-button>
            <el-button size="small" @click="checkMmConfig" :loading="mmConfigChecking" title="调用 mihomo -t 校验磁盘上的 config.yaml（不会包含未保存的改动）">测试配置</el-button>
            <el-button size="small" type="primary" @click="saveMmConfig" :loading="mmConfigSaving">保存</el-button>
          </div>
        </div>
        <div v-if="mmConfigError" class="mh-config-error">{{ mmConfigError }}</div>
        <pre v-if="mmConfigCheckOutput" class="mh-output">{{ mmConfigCheckOutput }}</pre>
        <textarea
          v-model="mmConfigText"
          class="mh-config-editor"
          spellcheck="false"
          placeholder="配置文件内容将在此显示..." />
      </el-tab-pane>

      <!-- ── Tab 4: 安装管理 ── -->
      <el-tab-pane label="安装管理" name="install">
        <!-- 版本信息 -->
        <div class="mh-install-version-card">
          <div class="mh-info-grid">
            <div class="mh-info-item">
              <span class="mh-info-label">已安装版本</span>
              <span class="mh-info-value">{{ mmStatus.binary_version || '未知' }}</span>
            </div>
            <div class="mh-info-item">
              <span class="mh-info-label">远端最新版本</span>
              <span class="mh-info-value">{{ mmBinaryVersionInfo.remote_version || '—' }}</span>
            </div>
            <div class="mh-info-item">
              <span class="mh-info-label">安装目录</span>
              <span class="mh-info-value">/data/kano_plugins/mihomo</span>
            </div>
            <div class="mh-info-item">
              <el-tag v-if="mmBinaryVersionInfo.remote_version && !mmBinaryVersionInfo.installed" type="info" size="small">未安装</el-tag>
              <el-tag v-else-if="mmBinaryVersionInfo.has_update" type="warning" size="small">有新版本</el-tag>
              <el-tag v-else-if="mmBinaryVersionInfo.remote_version && !mmBinaryVersionInfo.has_update" type="success" size="small">已是最新</el-tag>
            </div>
          </div>
          <div style="display:flex;gap:8px;margin-top:12px;flex-wrap:wrap">
            <el-button size="small" @click="checkMmBinaryVersion" :loading="mmBinaryChecking">检查版本</el-button>
            <el-button size="small" type="primary"
              :loading="mmInstallStatus.state==='downloading'"
              :disabled="mmInstallStatus.state==='downloading'"
              @click="startMmInstall">
              {{ mmStatus.binary_version ? '更新内核' : '安装 Mihomo' }}
            </el-button>
            <el-button v-if="mmInstallStatus.state==='downloading'" size="small" type="danger" @click="cancelMmInstall">取消</el-button>
          </div>
        </div>

        <!-- 安装进度 -->
        <div v-if="['downloading','done','failed','canceled'].includes(mmInstallStatus.state)" class="mh-progress-area" style="margin-top:12px">
          <div style="display:flex;align-items:center;gap:8px;margin-bottom:6px">
            <el-tag :type="mmInstallTagType" size="small">{{ mmInstallLabel }}</el-tag>
            <span style="font-size:12px;color:#606266">{{ mmInstallStatus.msg }}</span>
          </div>
          <el-progress
            v-if="mmInstallStatus.state==='downloading'"
            :percentage="mmInstallStatus.percent"
            striped striped-flow :duration="10" />
        </div>

        <!-- 卸载区 -->
        <el-divider style="margin:16px 0 10px">卸载</el-divider>
        <div style="display:flex;gap:8px;flex-wrap:wrap">
          <el-button size="small" type="warning" @click="uninstallMm('soft')" :loading="mmUninstalling==='soft'">
            仅删除内核
          </el-button>
          <el-button size="small" type="danger" @click="uninstallMm('full')" :loading="mmUninstalling==='full'">
            完全卸载
          </el-button>
        </div>
      </el-tab-pane>

    </el-tabs>

    <template #footer>
      <el-button @click="mmDialogVisible = false">关闭</el-button>
    </template>
  </el-dialog>

  <!-- ───────── 网络设置弹窗 ───────── -->
  <el-dialog
    v-model="networkSettingsDialogVisible"
    title="网络设置"
    width="min(760px, 96vw)"
    :close-on-click-modal="true"
    class="wireless-dialog">
    <div class="settings-panel">
      <section class="settings-section network-airplane-section">
        <div class="network-airplane-copy">
          <div class="settings-section-title">飞行模式</div>
        </div>
        <div class="network-airplane-control">
          <el-switch
            :model-value="airplaneMode.enabled"
            :loading="airplaneMode.loading || networkApplying === 'airplane'"
            active-text="开"
            inactive-text="关"
            @change="(val: string | number | boolean) => setAirplaneMode(Boolean(val))" />
        </div>
      </section>

      <section class="settings-section">
        <div class="settings-section-title">网络制式</div>
        <div class="settings-inline network-mode-row">
          <el-select
            v-model="networkForm.net_select"
            class="net-select settings-select"
            popper-class="net-select-popper"
            placeholder="未知">
            <el-option v-for="opt in netSelectOptions" :key="opt.value" :label="opt.label" :value="opt.value" />
          </el-select>
          <el-button class="network-mode-apply" type="primary" :loading="networkApplying === 'mode'" @click="applyNetworkMode">应用</el-button>
        </div>
      </section>

      <section class="settings-section">
        <div class="settings-section-title">4G 锁频段</div>
        <el-checkbox-group v-model="networkForm.lte_bands" class="band-checkbox-grid">
          <el-checkbox-button v-for="band in lteBandOptions" :key="band" :label="band">B{{ band }}</el-checkbox-button>
        </el-checkbox-group>
        <div class="settings-actions">
          <el-button size="small" @click="lockCurrentLTEBands">锁当前频段</el-button>
          <el-button size="small" @click="selectAllLTEBands">自动</el-button>
          <el-button size="small" type="primary" :loading="networkApplying === 'lteBand'" @click="applyLTEBandLock">应用 4G 锁频</el-button>
        </div>
      </section>

      <section class="settings-section">
        <div class="settings-section-title">5G 锁频段</div>
        <el-checkbox-group v-model="networkForm.nr_bands" class="band-checkbox-grid">
          <el-checkbox-button v-for="band in nrBandOptions" :key="band" :label="band">N{{ band }}</el-checkbox-button>
        </el-checkbox-group>
        <div class="settings-actions">
          <el-button size="small" @click="lockCurrentNRBands">锁当前频段</el-button>
          <el-button size="small" @click="selectAllNRBands">自动</el-button>
          <el-button size="small" type="primary" :loading="networkApplying === 'nrBand'" @click="applyNRBandLock">应用 5G 锁频</el-button>
        </div>
      </section>

      <section class="settings-section">
        <div class="settings-section-title">小区锁定</div>
        <div class="cell-lock-grid">
          <div class="cell-lock-block">
            <div class="settings-small-title">4G 小区</div>
            <el-input v-model="networkForm.lock_lte_pci" placeholder="PCI" />
            <el-input v-model="networkForm.lock_lte_earfcn" placeholder="EARFCN" />
            <div class="settings-actions">
              <el-button size="small" @click="fillCurrentLTECell">填入当前小区</el-button>
              <el-button size="small" @click="clearLTECell">解锁</el-button>
              <el-button size="small" type="primary" :loading="networkApplying === 'lteCell'" @click="applyLTECellLock">应用</el-button>
            </div>
          </div>
          <div class="cell-lock-block">
            <div class="settings-small-title">5G 小区</div>
            <el-input v-model="networkForm.lock_nr_pci" placeholder="PCI" />
            <el-input v-model="networkForm.lock_nr_earfcn" placeholder="ARFCN" />
            <el-input v-model="networkForm.lock_nr_band" placeholder="Band，例如 78" />
            <div class="settings-actions">
              <el-button size="small" @click="fillCurrentNRCell">填入当前小区</el-button>
              <el-button size="small" @click="clearNRCell">解锁</el-button>
              <el-button size="small" type="primary" :loading="networkApplying === 'nrCell'" @click="applyNRCellLock">应用</el-button>
            </div>
          </div>
        </div>
      </section>
    </div>
    <template #footer>
      <el-button @click="networkSettingsDialogVisible = false">关闭</el-button>
    </template>
  </el-dialog>

  <!-- ───────── WiFi 设置弹窗 ───────── -->
  <el-dialog
    v-model="wifiSettingsDialogVisible"
    title="WiFi 设置"
    width="min(720px, 96vw)"
    :close-on-click-modal="true"
    class="wireless-dialog">
    <div class="settings-panel">

      <div class="wifi-settings-grid">
        <section class="settings-section wifi-radio-card">
          <div>
            <div class="settings-section-title">2.4G WiFi</div>
            <div class="wifi-radio-subtitle">{{ wifiForm.wifi24_enabled ? '当前已开启' : '当前已关闭' }}，应用后立即生效</div>
          </div>
          <div class="wifi-card-control">
            <el-switch
              v-model="wifiForm.wifi24_enabled"
              active-text="开启"
              inactive-text="关闭" />
            <el-button size="small" type="primary" :loading="wifiSettingsSaving === 'radio24'" @click="applyWifi24State">应用</el-button>
          </div>
        </section>
        <section class="settings-section wifi-radio-card">
          <div>
            <div class="settings-section-title">5G WiFi</div>
            <div class="wifi-radio-subtitle">{{ wifiForm.wifi5_enabled ? '当前已开启' : '当前已关闭' }}，应用后立即生效</div>
          </div>
          <div class="wifi-card-control">
            <el-switch
              v-model="wifiForm.wifi5_enabled"
              active-text="开启"
              inactive-text="关闭" />
            <el-button size="small" type="primary" :loading="wifiSettingsSaving === 'radio5'" @click="applyWifi5State">应用</el-button>
          </div>
        </section>
      </div>
      <section v-if="true" class="settings-section">
        <div class="wifi-tuning-grid">
          <div class="wifi-tuning-item">
            <div class="settings-title-row">
              <span class="settings-section-title">性能模式</span>
              <el-tooltip
                content="高性能会关闭 WiFi 省电策略，提升无线响应和稳定性，但耗电和发热可能增加。"
                placement="top">
                <span class="settings-help-icon">!</span>
              </el-tooltip>
            </div>
            <el-switch
              v-model="wifiForm.high_performance"
              active-text="高性能"
              inactive-text="省电" />
            <div class="settings-actions wifi-setting-actions">
              <el-button size="small" type="primary" :loading="wifiSettingsSaving === 'psm'" @click="applyWifiPerformanceSetting">应用</el-button>
            </div>
          </div>
          <div class="wifi-tuning-item wifi-power-control">
            <div class="settings-title-row">
              <span class="settings-section-title">发射功率</span>
              <span class="wifi-value-pill">{{ wifiForm.txpower }}%</span>
            </div>
            <div class="wifi-distance-options">
              <button
                v-for="opt in wifiTxPowerOptions"
                :key="opt.value"
                class="wifi-distance-option"
                :class="{ active: wifiForm.txpower === opt.value }"
                type="button"
                @click="wifiForm.txpower = opt.value">
                <span>{{ opt.label }}</span>
                <small>{{ opt.value }}%</small>
              </button>
            </div>
            <div class="settings-actions wifi-setting-actions">
              <el-button size="small" type="primary" :loading="wifiSettingsSaving === 'txpower'" @click="applyWifiTxPowerSetting">应用</el-button>
            </div>
          </div>
          <div class="wifi-tuning-item">
            <div class="settings-title-row">
              <span class="settings-section-title">国家码</span>
              <el-tooltip
                content="国家码会同时应用到 2.4G 和 5G WiFi，重启后生效，并会使 2.4G 和 5G 都处于开启状态。它会影响可用信道和发射限制，通常中国大陆填写 CN。"
                placement="top">
                <span class="settings-help-icon">!</span>
              </el-tooltip>
            </div>
            <el-input v-model="wifiForm.country" maxlength="2" placeholder="CN" />
            <div class="settings-actions wifi-setting-actions">
              <el-button size="small" type="primary" :loading="wifiSettingsSaving === 'country'" @click="applyWifiCountrySetting">应用</el-button>
            </div>
          </div>
          <div class="wifi-tuning-item">
            <div class="settings-title-row">
              <span class="settings-section-title">MLO 多链路聚合</span>
              <el-tooltip
                content="Wi-Fi 7 MLO 技术，可同时使用多个频段传输，提升速度和稳定性。开启后 2.4G 加密需为 SAE 模式。"
                placement="top">
                <span class="settings-help-icon">!</span>
              </el-tooltip>
            </div>
            <el-switch
              v-model="wifiForm.mlo"
              active-text="开启"
              inactive-text="关闭" />
            <div class="settings-actions wifi-setting-actions">
              <el-button size="small" type="primary" :loading="wifiSettingsSaving === 'mlo'" @click="applyWifiMloSetting">应用</el-button>
            </div>
          </div>
          <div class="wifi-tuning-item">
            <div class="settings-title-row">
              <span class="settings-section-title">Band Steering 频段引导</span>
              <el-tooltip
                content="自动引导支持 5G 的设备连接 5G 频段，提升整体网络体验。"
                placement="top">
                <span class="settings-help-icon">!</span>
              </el-tooltip>
            </div>
            <el-switch
              v-model="wifiForm.lbd"
              active-text="开启"
              inactive-text="关闭" />
            <div class="settings-actions wifi-setting-actions">
              <el-button size="small" type="primary" :loading="wifiSettingsSaving === 'lbd'" @click="applyWifiLbdSetting">应用</el-button>
            </div>
          </div>
          <div class="wifi-tuning-item">
            <div class="settings-title-row">
              <span class="settings-section-title">波束成形</span>
              <el-tooltip
                content="波束成形技术，定向增强信号强度，提升远距离和穿墙性能。"
                placement="top">
                <span class="settings-help-icon">!</span>
              </el-tooltip>
            </div>
            <el-switch
              v-model="wifiForm.beamforming"
              active-text="开启"
              inactive-text="关闭" />
            <div class="settings-actions wifi-setting-actions">
              <el-button size="small" type="primary" :loading="wifiSettingsSaving === 'beamforming'" @click="applyWifiBeamformingSetting">应用</el-button>
            </div>
          </div>
        </div>
      </section>
    </div>
    <template #footer>
      <el-button @click="wifiSettingsDialogVisible = false">关闭</el-button>
    </template>
  </el-dialog>

  <!-- ───────── 系统工具弹窗 ───────── -->
  <el-dialog
    v-model="systemToolsDialogVisible"
    title="系统工具"
    width="min(760px, 96vw)"
    :close-on-click-modal="!localSpeedTest.running"
    class="wireless-dialog">
    <el-tabs v-model="systemToolsActiveTab" class="system-tools-tabs">
      <el-tab-pane label="流量测速" name="speedtest">
        <div class="local-speedtest-panel">
      <div class="local-speedtest-header">
        <div>
          <div class="settings-section-title">测速地址
            <el-tooltip
                content="通过设备后端代理下载测速源，避免浏览器跨域限制。默认原神 PC 包下载源；自定义请填写 http/https 直链。"
                placement="top">
                <span class="settings-help-icon" size="small" style="margin-left: 4px;">!</span>
              </el-tooltip>
          </div>
          
        </div>
        <div class="local-speedtest-url-field">
          <el-input
            v-model="localSpeedTest.url"
            class="local-speedtest-url"
            :disabled="localSpeedTest.running"
            placeholder="https://..."
            clearable
            @blur="fillDefaultUrlIfEmpty" />
          
        </div>
      </div>

      <div class="local-speedtest-options">
        <div class="local-speedtest-option">
          <span>多线程</span>
          <el-input-number
            v-model="localSpeedTest.threads"
            :min="1"
            :max="8"
            :step="1"
            :disabled="localSpeedTest.running"
            controls-position="right" />
        </div>
        <div class="local-speedtest-option">
          <span>循环</span>
          <el-switch
            v-model="localSpeedTest.loop"
            :disabled="localSpeedTest.running"
            active-text="开"
            inactive-text="关" />
        </div>
      </div>

      <div class="local-speedtest-meter">
        <div class="local-speedtest-value">{{ localSpeedTest.currentSpeed }}</div>
        <div class="local-speedtest-label">当前速度</div>
        <el-progress
          :percentage="localSpeedTest.progress"
          :stroke-width="10"
          :show-text="false"
          striped
          :striped-flow="localSpeedTest.running" />
      </div>

      <div v-if="localSpeedTest.running || speedChart.hasData" class="local-speedtest-chart">
        <div class="local-speedtest-chart-head">
          <span>速度曲线</span>
          <span v-if="speedChart.max > 0" class="lst-peak">峰值 {{ speedChart.max.toFixed(1) }} Mbps</span>
        </div>
        <div class="local-speedtest-plot">
          <div class="lst-ylabels">
            <span v-for="g in speedChart.ygrid" :key="'yl-' + g.y" :style="{ top: g.y + 'px' }">{{ g.label }}</span>
          </div>
          <div class="lst-main">
            <svg class="local-speedtest-chart-svg" :viewBox="`0 0 ${SPEED_CHART_W} ${SPEED_CHART_H}`" preserveAspectRatio="none">
              <g class="lst-grid">
                <line v-for="g in speedChart.xgrid" :key="'vx-' + g.x" :x1="g.x" y1="0" :x2="g.x" :y2="SPEED_CHART_H" />
                <line v-for="g in speedChart.ygrid" :key="'hy-' + g.y" x1="0" :y1="g.y" :x2="SPEED_CHART_W" :y2="g.y" />
              </g>
              <polyline v-if="speedChart.area" :points="speedChart.area" class="lst-area" />
              <polyline :points="speedChart.points" class="lst-line" vector-effect="non-scaling-stroke" />
            </svg>
            <div class="lst-xlabels">
              <span v-for="g in speedChart.xgrid" :key="'xl-' + g.x" :style="{ left: g.xPct + '%' }">{{ g.label }}</span>
            </div>
          </div>
        </div>
      </div>

      <div class="local-speedtest-stats">
        <div>
          <span>已下载</span>
          <strong>{{ localSpeedTest.downloaded }}</strong>
        </div>
        <div>
          <span>平均速度</span>
          <strong>{{ localSpeedTest.avgSpeed }}</strong>
        </div>
        <div>
          <span>耗时</span>
          <strong>{{ localSpeedTest.elapsed }}</strong>
        </div>
        <div>
          <span>线程</span>
          <strong>{{ localSpeedTest.activeThreads || localSpeedTest.threads }}</strong>
        </div>
      </div>

      <div v-if="localSpeedTest.message" class="local-speedtest-message">{{ localSpeedTest.message }}</div>
        </div>
      </el-tab-pane>

      <el-tab-pane label="短信转发" name="sms">
        <div class="system-tool-panel">
          <div class="settings-section-title">短信转发</div>
          <div class="sms-forward-grid">
            <section class="system-tool-section">
              <div class="system-tool-section-title">Bark</div>
              <el-switch v-model="smsForward.barkEnabled" active-text="启用" inactive-text="关闭" />
              <el-input v-model="smsForward.barkUrl" placeholder="https://api.day.app/你的Key?icon=https://..." clearable />
              <el-input v-model="smsForward.barkGroup" placeholder="Bark 分组（可选，如 SMS）" clearable />
            </section>
            <section class="system-tool-section">
              <div class="system-tool-section-title">TG Bot</div>
              <el-switch v-model="smsForward.tgEnabled" active-text="启用" inactive-text="关闭" />
              <el-input v-model="smsForward.tgBotToken" placeholder="Bot Token" clearable show-password />
              <el-input v-model="smsForward.tgChatId" placeholder="Chat ID" clearable />
            </section>
            <section class="system-tool-section">
              <div class="system-tool-section-title">企业微信</div>
              <el-switch v-model="smsForward.wecomEnabled" active-text="启用" inactive-text="关闭" />
              <el-input v-model="smsForward.wecomWebhook" placeholder="https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=..." clearable />
            </section>
            <section class="system-tool-section">
              <div class="system-tool-section-title">Plus Push</div>
              <el-switch v-model="smsForward.plusEnabled" active-text="启用" inactive-text="关闭" />
              <el-input v-model="smsForward.plusToken" placeholder="Token（在 pushplus.plus 获取）" clearable show-password />
              <el-input v-model="smsForward.plusTopic" placeholder="群组编码（可选）" clearable />
              <el-select v-model="smsForward.plusTemplate" style="width:100%">
                <el-option label="HTML" value="html" />
                <el-option label="JSON" value="json" />
                <el-option label="Markdown" value="markdown" />
                <el-option label="TXT" value="txt" />
              </el-select>
            </section>
          </div>
          <div class="system-tool-actions">
            <el-button size="small" :loading="smsForward.loading" @click="loadSmsMessages">刷新短信</el-button>
            <el-button size="small" :loading="smsForward.configSaving" @click="saveSmsForwardConfig">保存配置</el-button>
            <el-button size="small" type="primary" :loading="smsForward.forwarding" @click="forwardLatestSms">发送最新一条</el-button>
          </div>
          <div class="sms-forward-switches">
            <div class="local-speedtest-option">
              <span>后台监听</span>
              <el-switch
                :model-value="smsForward.running"
                :loading="smsForward.controlChanging"
                active-text="开"
                inactive-text="关"
                @change="(val: string | number | boolean) => setSmsForwardRunning(Boolean(val))" />
            </div>
            <div class="local-speedtest-option">
              <span>开机自启</span>
              <el-switch
                :model-value="smsForward.autostartEnabled"
                :loading="smsForward.autostartChanging"
                active-text="开"
                inactive-text="关"
                @change="(val: string | number | boolean) => setSmsForwardAutostart(Boolean(val))" />
            </div>
          </div>
          <div class="sms-forward-hint">后台每 {{ smsForward.pollInterval }} 秒轮询新短信；开机自启会在 webssh 启动时自动开启监听。</div>
          <div v-if="smsForward.status" class="local-speedtest-message">{{ smsForward.status }}</div>
          <div class="sms-message-list">
            <div v-for="msg in smsMessages" :key="msg.id" class="sms-message-item">
              <div class="sms-message-meta">
                <span>#{{ msg.id }}</span>
                <strong>{{ msg.number || '未知号码' }}</strong>
                <span>{{ msg.date }}</span>
              </div>
              <div class="sms-message-content">{{ msg.content }}</div>
            </div>
            <div v-if="!smsForward.loading && smsMessages.length === 0" class="system-tool-empty">暂无短信</div>
          </div>
        </div>
      </el-tab-pane>

      <el-tab-pane label="rc.local" name="rcLocal">
        <div class="system-tool-panel">
          <div class="system-tool-header">
            <div>
              <div class="settings-section-title">/etc/rc.local</div>
              <div class="system-tool-hint">保存后会写入设备本机文件，并设置为可执行权限。</div>
            </div>
            <el-button size="small" :loading="rcLocal.loading" @click="loadRcLocal">刷新</el-button>
          </div>
          <el-input
            v-model="rcLocal.content"
            type="textarea"
            :autosize="{ minRows: 14, maxRows: 22 }"
            spellcheck="false"
            class="rc-local-editor"
            placeholder="#!/bin/sh" />
          <div v-if="rcLocal.status" class="local-speedtest-message">{{ rcLocal.status }}</div>
        </div>
      </el-tab-pane>

      <el-tab-pane label="FRP 内网穿透" name="frpc">
        <div class="system-tool-panel">
          <!-- 区域 1：总览 + 控制按钮 -->
          <div class="system-tool-header">
            <div>
              <div class="settings-section-title">FRP 内网穿透</div>
              <div class="system-tool-hint">管理 frpc 客户端，配置内网穿透代理。</div>
            </div>
            <el-button size="small" :loading="frpc.loading" @click="loadFrpcStatus">刷新</el-button>
          </div>

          <section class="system-tool-section">
            <div class="system-tool-section-title">运行状态</div>
            <div class="mh-info-grid">
              <div class="mh-info-item">
                <span class="mh-info-label">安装状态</span>
                <span class="mh-info-value" :class="frpc.installed ? 'ts-ok' : 'ts-muted'">{{ frpc.installed ? '已安装' : '未安装' }}</span>
              </div>
              <div class="mh-info-item">
                <span class="mh-info-label">运行状态</span>
                <span class="mh-info-value" :class="frpc.running ? 'ts-ok' : 'ts-warn'">{{ frpc.running ? '运行中' : '已停止' }}</span>
              </div>
              <div class="mh-info-item">
                <span class="mh-info-label">PID</span>
                <span class="mh-info-value">{{ frpc.pid || '-' }}</span>
              </div>
              <div class="mh-info-item">
                <span class="mh-info-label">版本</span>
                <span class="mh-info-value">{{ frpc.version || '-' }}</span>
              </div>
              <div class="mh-info-item">
                <span class="mh-info-label">API 状态</span>
                <span class="mh-info-value" :class="frpc.apiReachable ? 'ts-ok' : 'ts-warn'">{{ frpc.apiReachable ? '可达' : '不可达' }}</span>
              </div>
            </div>
          </section>

          <section class="system-tool-section">
            <div class="system-tool-section-title">控制</div>
            <div class="system-tool-actions">
              <el-button type="success" size="small" :loading="frpc.controlLoading" :disabled="!frpc.installed || frpc.running" @click="frpcControl('start')">启动</el-button>
              <el-button type="warning" size="small" :loading="frpc.controlLoading" :disabled="!frpc.installed || !frpc.running" @click="frpcControl('restart')">重启</el-button>
              <el-button type="danger" size="small" :loading="frpc.controlLoading" :disabled="!frpc.installed || !frpc.running" @click="frpcControl('stop')">停止</el-button>
              <el-button size="small" :loading="frpc.controlLoading" :disabled="!frpc.installed || !frpc.running" @click="frpcControl('reload')">热重载</el-button>
            </div>
          </section>

          <section class="system-tool-section">
            <div class="system-tool-section-title">自启动</div>
            <div class="mh-info-item">
              <span class="mh-info-label">自启动 frpc</span>
              <el-switch v-model="frpc.autostartEnabled" :loading="frpc.autostartChanging" @change="setFrpcAutostart" active-text="开" inactive-text="关" />
            </div>
          </section>

          <section class="system-tool-section">
            <div class="system-tool-section-title">安装 / 卸载</div>
            <div v-if="frpc.loading" style="margin-bottom:10px">
              <el-progress :percentage="frpcInstallProgress.percent" :stroke-width="18" :text-inside="true" :status="frpcInstallProgress.state === 'done' ? 'success' : frpcInstallProgress.state === 'failed' ? 'exception' : undefined" />
              <p style="margin:6px 0 0;font-size:12px;color:rgba(255,255,255,0.7);">{{ frpcInstallProgress.msg }}</p>
            </div>
            <div style="display:flex;gap:8px;flex-wrap:wrap;align-items:center;">
              <el-button v-if="!frpc.installed" type="primary" size="small" :loading="frpc.loading" @click="installFrpc">安装 frpc</el-button>
              <el-button v-if="frpc.installed" type="danger" size="small" :loading="frpc.loading" @click="uninstallFrpc">卸载 frpc</el-button>
              <el-button size="small" :loading="frpc.loading" @click="checkFrpcRemoteVersion">检查最新版本</el-button>
              <span v-if="frpc.remoteVersion" class="ts-code" style="font-size:12px;margin-left:4px;">最新: {{ frpc.remoteVersion }}</span>
            </div>
          </section>

          <!-- 区域 2：代理列表 -->
          <section class="system-tool-section" style="margin-top:12px">
            <div class="system-tool-section-title" style="display:flex;justify-content:space-between;align-items:center;">
              <span>代理列表</span>
              <el-button size="small" type="primary" :disabled="!frpc.installed" @click="frpcAddDialogVisible = true; frpcNewProxy.name = ''; frpcNewProxy.type = 'tcp'; frpcNewProxy.localIP = '127.0.0.1'; frpcNewProxy.localPort = 80; frpcNewProxy.remotePort = 0; frpcNewProxy.customDomains = ''; frpcNewProxy.subdomain = '';">添加代理</el-button>
            </div>
            <div v-if="frpc.proxiesLoading" style="text-align:center;padding:16px 0;">
              <div class="loading-spinner" style="width:24px;height:24px;border-width:2px;margin:0 auto 8px;"></div>
              <p style="color:rgba(255,255,255,0.6);margin:0;font-size:13px;">加载代理列表...</p>
            </div>
            <div v-else-if="frpc.proxies.length === 0" style="text-align:center;padding:16px 0;color:rgba(255,255,255,0.5);font-size:13px;">
              暂无代理
            </div>
            <el-table v-else :data="frpc.proxies" size="small" style="width:100%" max-height="240">
              <el-table-column prop="name" label="名称" min-width="90" show-overflow-tooltip />
              <el-table-column prop="type" label="类型" width="70" />
              <el-table-column label="状态" width="70">
                <template #default="{ row }">
                  <span :class="row.status === 'running' ? 'ts-ok' : 'ts-warn'" style="font-size:12px;">{{ row.status === 'running' ? '运行' : '停止' }}</span>
                </template>
              </el-table-column>
              <el-table-column label="本地地址" min-width="120" show-overflow-tooltip>
                <template #default="{ row }">{{ row.localIP || '127.0.0.1' }}:{{ row.localPort }}</template>
              </el-table-column>
              <el-table-column label="远程地址" min-width="140" show-overflow-tooltip>
                <template #default="{ row }">
                  <span v-if="row.customDomains">{{ row.customDomains }}</span>
                  <span v-else-if="row.subdomain">{{ row.subdomain }}</span>
                  <span v-else>:{{ row.remotePort }}</span>
                </template>
              </el-table-column>
              <el-table-column label="操作" width="60" fixed="right">
                <template #default="{ row }">
                  <el-button type="danger" size="small" link @click="deleteFrpcProxy(row.name)">删除</el-button>
                </template>
              </el-table-column>
            </el-table>
          </section>

          <!-- 区域 3：配置文件编辑 -->
          <section class="system-tool-section" style="margin-top:12px">
            <div class="system-tool-section-title" style="display:flex;justify-content:space-between;align-items:center;">
              <span>配置文件 (frpc.toml)</span>
              <div style="display:flex;gap:6px;">
                <el-button size="small" :loading="frpc.configSaving" type="primary" @click="saveFrpcConfig">保存</el-button>
                <el-button size="small" :loading="frpc.controlLoading" @click="frpcControl('reload')">重新加载</el-button>
              </div>
            </div>
            <el-input
              v-model="frpc.configContent"
              type="textarea"
              :autosize="{ minRows: 10, maxRows: 22 }"
              spellcheck="false"
              placeholder="# frpc 配置文件内容"
              style="font-family:monospace;font-size:13px;" />
          </section>
        </div>
      </el-tab-pane>

      <el-tab-pane label="Tailscale" name="tailscale">
        <div class="mh-info-grid" style="margin:0 0 12px">
          <div class="mh-info-item">
            <span class="mh-info-label">安装状态</span>
            <span class="mh-info-value" :class="tsStatus.installed ? 'ts-ok' : 'ts-muted'">{{ tsStatus.installed ? '已安装' : '未安装' }}</span>
          </div>
          <div class="mh-info-item">
            <span class="mh-info-label">运行状态</span>
            <span class="mh-info-value" :class="tsStatus.running ? 'ts-ok' : 'ts-warn'">{{ tsStatus.running ? '运行中' : '已停止' }}</span>
          </div>
          <div class="mh-info-item">
            <span class="mh-info-label">Tailscale IP</span>
            <span class="mh-info-value ts-code">{{ tsStatus.tsIP || '-' }}</span>
          </div>
          <div class="mh-info-item">
            <span class="mh-info-label">主机名</span>
            <span class="mh-info-value ts-code">{{ tsStatus.hostname || '-' }}</span>
          </div>
          <div class="mh-info-item">
            <span class="mh-info-label">版本</span>
            <span class="mh-info-value">
              {{ tsStatus.version || '-' }}
              <span v-if="tsHasUpdate" style="color:#F56C6C;font-size:12px;margin-left:4px;">有新版本</span>
            </span>
          </div>
          <div v-if="tsRemoteVersion" class="mh-info-item">
            <span class="mh-info-label">最新版本</span>
            <span class="mh-info-value ts-code">{{ tsRemoteVersion }}</span>
          </div>
        </div>
        <div v-if="tsStatus.loginUrl" class="ts-card" style="margin-bottom:12px">
          <div class="mh-info-item" style="margin-bottom:8px">
            <span class="mh-info-label">登录链接</span>
            <el-input v-model="tsStatus.loginUrl" readonly size="small" />
          </div>
          <el-button size="small" type="primary" @click="copyTsLoginUrl">复制链接</el-button>
        </div>
        <div class="mh-sub-section" style="margin-bottom:12px">
          <div class="settings-section-title">子网路由</div>
          <div class="mh-info-grid">
            <div class="mh-info-item">
              <span class="mh-info-label">宣告路由</span>
              <el-switch v-model="tsForm.advertiseRoutes" active-text="开" inactive-text="关" />
            </div>
            <div class="mh-info-item">
              <span class="mh-info-label">接受路由</span>
              <el-switch v-model="tsForm.acceptRoutes" active-text="开" inactive-text="关" />
            </div>
            <div class="mh-info-item">
              <span class="mh-info-label">SNAT</span>
              <el-switch v-model="tsForm.snat" active-text="开" inactive-text="关" />
            </div>
          </div>
        </div>
        <div class="mh-sub-section" style="margin-bottom:12px">
          <div class="settings-section-title">开机自启</div>
          <div class="mh-info-grid">
            <div class="mh-info-item">
              <span class="mh-info-label">自启动 tailscaled</span>
              <el-switch v-model="tsAutoStart" :loading="tsAutoStartChanging" @change="toggleTsAutoStart" active-text="开" inactive-text="关" />
            </div>
          </div>
        </div>
        <div v-if="tsInstalling" style="margin-bottom:12px">
          <el-progress :percentage="tsInstallProgress.percent" :stroke-width="18" :text-inside="true" :status="tsInstallProgress.state === 'done' ? 'success' : tsInstallProgress.state === 'failed' ? 'exception' : undefined" />
          <p style="margin:6px 0 0;font-size:12px;color:rgba(255,255,255,0.7);">{{ tsInstallProgress.msg }}</p>
        </div>
        <div style="display:flex;gap:8px;flex-wrap:wrap">
          <el-button v-if="!tsStatus.installed" type="primary" :loading="tsInstalling" @click="installTailscale" style="flex:1;">安装</el-button>
          <el-button v-if="tsStatus.installed && tsHasUpdate" type="warning" :loading="tsInstalling" @click="updateTailscale" style="flex:1;">更新到 {{ tsRemoteVersion }}</el-button>
          <el-button v-if="tsStatus.installed && !tsStatus.running" type="success" :loading="tsLoading" @click="startTailscale" style="flex:1;">启动</el-button>
          <el-button v-if="tsStatus.installed && tsStatus.running" type="danger" :loading="tsLoading" @click="stopTailscale" style="flex:1;">停止</el-button>
          <el-button v-if="tsStatus.installed && tsStatus.running" type="primary" :loading="tsLoading" @click="loginTailscale" style="flex:1;">登录</el-button>
          <el-button v-if="tsStatus.installed && tsStatus.running" :loading="tsLoading" @click="logoutTailscale" style="flex:1;">登出</el-button>
          <el-button v-if="tsStatus.installed" :loading="tsUninstalling" @click="uninstallTailscale" style="flex:1;">卸载</el-button>
          <el-button :loading="tsCheckingUpdate" @click="checkTsUpdate" style="flex:1;">检查更新</el-button>
          <el-button :loading="tsRefreshing" @click="refreshTsStatus" style="flex:1;">刷新</el-button>
        </div>
        <pre v-if="tsLog" class="ts-log" style="margin-top:12px">{{ tsLog }}</pre>
      </el-tab-pane>

      <el-tab-pane label="SIM 切卡" name="simswitch">
        <div class="sim-netinfo" style="margin:0 0 12px">{{ simNetInfo }}</div>
        <div class="sim-warning" style="margin-bottom:12px">
          <strong>⚠️ 高风险操作</strong><br>
          仅适用于飞猫分身卡，非分身卡会锁卡！<br>
          切换时请勿关闭浏览器或切换 WiFi。
        </div>
        <div class="mh-sub-section" style="margin-bottom:12px">
          <div class="settings-section-title">切卡操作</div>
          <div style="display:flex;gap:8px;flex-wrap:wrap;margin-top:8px">
            <el-button type="primary" :disabled="simCdSec > 0 || simSwitching" :loading="simSwitching && simSwitchingTo === '移动'" @click="switchSim('0200', '移动')" style="flex:1;">
              {{ simCdSec > 0 ? `移动 (${simCdSec}s)` : '切换移动' }}
            </el-button>
            <el-button type="success" :disabled="simCdSec > 0 || simSwitching" :loading="simSwitching && simSwitchingTo === '联通'" @click="switchSim('0100', '联通')" style="flex:1;">
              {{ simCdSec > 0 ? `联通 (${simCdSec}s)` : '切换联通' }}
            </el-button>
            <el-button type="warning" :disabled="simCdSec > 0 || simSwitching" :loading="simSwitching && simSwitchingTo === '电信'" @click="switchSim('0300', '电信')" style="flex:1;">
              {{ simCdSec > 0 ? `电信 (${simCdSec}s)` : '切换电信' }}
            </el-button>
          </div>
        </div>
        <el-button :loading="simRefreshing" @click="refreshSimStatus" style="width:100%;">刷新网络状态</el-button>
        <pre v-if="simLog" class="sim-log" style="margin-top:12px">{{ simLog }}</pre>
      </el-tab-pane>

      <el-tab-pane label="Hosts" name="hosts">
        <div class="system-tool-panel">
          <div class="system-tool-header">
            <div>
              <div class="settings-section-title">Hosts 管理</div>
              <div class="system-tool-hint">编辑设备本机 /etc/hosts，保存前自动备份，可刷新 DNS 立即生效。</div>
            </div>
            <el-button size="small" :loading="hosts.loading" @click="loadHosts">刷新</el-button>
          </div>

          <div class="hosts-stat-grid" style="margin-bottom:12px">
            <div class="hosts-stat-item">
              <span class="hosts-stat-label">总行数</span>
              <span class="hosts-stat-value">{{ hosts.lines }}</span>
            </div>
            <div class="hosts-stat-item">
              <span class="hosts-stat-label">有效条目</span>
              <span class="hosts-stat-value">{{ hosts.entries }}</span>
            </div>
            <div class="hosts-stat-item">
              <span class="hosts-stat-label">备份</span>
              <span class="hosts-stat-value" :class="hosts.hasBackup ? 'hosts-ok' : 'hosts-warn'">
                {{ hosts.hasBackup ? `${hosts.backupSize} B` : '无' }}
              </span>
            </div>
            <div class="hosts-stat-item">
              <span class="hosts-stat-label">dnsmasq</span>
              <span class="hosts-stat-value" :class="hosts.dnsmasq ? 'hosts-ok' : 'hosts-warn'">
                {{ hosts.dnsmasq ? '可用' : '不存在' }}
              </span>
            </div>
          </div>

          <el-input
            v-model="hosts.content"
            type="textarea"
            :rows="16"
            placeholder="127.0.0.1 localhost"
            spellcheck="false"
            class="hosts-editor" />

          <div class="system-tool-actions hosts-actions" style="margin-top:12px">
            <el-button type="primary" :loading="hosts.saving" @click="saveHosts">保存</el-button>
            <el-button type="success" :loading="hosts.saving" :disabled="!hosts.dnsmasq" @click="saveAndReloadDns">保存 + 刷新 DNS</el-button>
            <el-button :loading="hosts.saving" :disabled="!hosts.hasBackup" @click="restoreHosts">恢复备份</el-button>
            <el-button @click="appendZteBlock">追加 ZTE 屏蔽</el-button>
            <el-button @click="resetHostsSkeleton">重置骨架</el-button>
          </div>

          <div v-if="!hosts.writable" class="hosts-readonly-warn">
            ⚠️ /etc/hosts 可能不可写（rootfs 只读），如保存失败请先执行 mount -o remount,rw /
          </div>

          <div v-if="hosts.status" class="local-speedtest-message">{{ hosts.status }}</div>
        </div>
      </el-tab-pane>

      <!-- ── 小区基站查询（隐藏，输入 uu60 解锁） ── -->
      <el-tab-pane v-if="cellLookupUnlocked" label="小区查询" name="cell">
        <div class="system-tool-panel">
          <div class="system-tool-header">
            <div>
              <div class="settings-section-title">小区基站查询</div>
              <div class="system-tool-hint">查询基站/小区参数，支持 CGI、PCI+频点、站号、站名、自动获取</div>
            </div>
            <div style="display:flex;gap:8px">
              <el-button size="small" :loading="cellLookup.loading" @click="loadCellLookupData">刷新数据</el-button>
              <el-button size="small" type="danger" plain @click="uninstallCellLookupData">卸载</el-button>
            </div>
          </div>

          <!-- 数据状态 -->
          <div class="cell-status" v-if="cellLookup.status">
            <span v-html="cellLookup.status"></span>
          </div>

          <!-- 上传区域 -->
          <div v-if="!cellLookup.dataLoaded" class="cell-upload-area">
            <div class="cell-upload-hint">数据未加载，请上传 cell_data.json.gz 文件：</div>
            <el-upload
              action="/api/system/cell-lookup/upload"
              :show-file-list="false"
              :before-upload="beforeCellDataUpload"
              :http-request="uploadCellDataFile"
              accept=".gz,.json">
              <el-button type="primary" :loading="cellLookup.saving">
                {{ cellLookup.saving ? cellLookup.uploadText : '选择 cell_data.json.gz 上传' }}
              </el-button>
            </el-upload>
            <el-progress
              v-if="cellLookup.saving && cellLookup.uploadProgress > 0"
              :percentage="cellLookup.uploadProgress"
              :stroke-width="20"
              :text-inside="true"
              style="margin-top:10px" />
          </div>

          <!-- 查询区 -->
          <div v-if="cellLookup.dataLoaded">
            <!-- 查询模式切换 -->
            <div class="cell-query-tabs">
              <el-button-group>
                <el-button size="small" :type="cellLookup.activeQueryTab === 'cgi' ? 'primary' : ''" @click="cellLookup.activeQueryTab = 'cgi'">CGI</el-button>
                <el-button size="small" :type="cellLookup.activeQueryTab === 'pci' ? 'primary' : ''" @click="cellLookup.activeQueryTab = 'pci'">PCI+频点</el-button>
                <el-button size="small" :type="cellLookup.activeQueryTab === 'sn' ? 'primary' : ''" @click="cellLookup.activeQueryTab = 'sn'">站号</el-button>
                <el-button size="small" :type="cellLookup.activeQueryTab === 'name' ? 'primary' : ''" @click="cellLookup.activeQueryTab = 'name'">站名</el-button>
                <el-button size="small" :type="cellLookup.activeQueryTab === 'auto' ? 'primary' : ''" @click="cellLookup.activeQueryTab = 'auto'">自动获取</el-button>
              </el-button-group>
            </div>

            <!-- CGI 查询 -->
            <div v-if="cellLookup.activeQueryTab === 'cgi'" class="cell-query-input">
              <el-input v-model="cellLookup.cgiInput" placeholder="CGI 如 460-15-3223744-22" @keyup.enter="doCellLookup('cgi')" />
              <el-button type="primary" :loading="cellLookup.querying" @click="doCellLookup('cgi')">查询</el-button>
            </div>

            <!-- PCI + 频点查询 -->
            <div v-if="cellLookup.activeQueryTab === 'pci'" class="cell-query-input">
              <el-input v-model="cellLookup.pciInput" placeholder="PCI" style="width:120px" @keyup.enter="doCellLookup('pci')" />
              <el-input v-model="cellLookup.earfcnInput" placeholder="EARFCN" style="width:160px" @keyup.enter="doCellLookup('pci')" />
              <el-button type="primary" :loading="cellLookup.querying" @click="doCellLookup('pci')">查询</el-button>
            </div>

            <!-- 站号查询 -->
            <div v-if="cellLookup.activeQueryTab === 'sn'" class="cell-query-input">
              <el-input v-model="cellLookup.snInput" placeholder="站号 eNBID 如 3223744" @keyup.enter="doCellLookup('sn')" />
              <el-button type="primary" :loading="cellLookup.querying" @click="doCellLookup('sn')">查询</el-button>
            </div>

            <!-- 站名查询 -->
            <div v-if="cellLookup.activeQueryTab === 'name'" class="cell-query-input">
              <el-input v-model="cellLookup.nameInput" placeholder="站名关键词 如 天和" @keyup.enter="doCellLookup('name')" />
              <el-button type="primary" :loading="cellLookup.querying" @click="doCellLookup('name')">查询</el-button>
            </div>

            <!-- 自动获取 -->
            <div v-if="cellLookup.activeQueryTab === 'auto'" class="cell-auto-panel">
              <el-button type="primary" :loading="cellLookup.querying" @click="doCellAutoLookup">从设备获取当前小区参数</el-button>
            </div>

            <!-- 查询结果 -->
            <div class="cell-results" v-if="cellLookup.results.length > 0 || cellLookup.deviceInfo">
              <!-- 设备小区参数 -->
              <div v-if="cellLookup.deviceInfo" class="cell-device-info">
                <div class="cell-device-title">当前设备小区参数</div>
                <div class="cell-device-grid">
                  <span>网络: {{ cellLookup.deviceInfo.net_type || '—' }}</span>
                  <span>PCI: {{ cellLookup.deviceInfo.pci || '—' }}</span>
                  <span>频点: {{ cellLookup.deviceInfo.earfcn || '—' }}</span>
                  <span>CellID: {{ cellLookup.deviceInfo.cell_id || '—' }}</span>
                  <span>RSRP: {{ cellLookup.deviceInfo.rsrp || '—' }}</span>
                  <span>运营商: {{ cellLookup.deviceInfo.operator || '—' }}</span>
                </div>
              </div>

              <!-- 查询结果列表 -->
              <div v-for="(r, i) in cellLookup.results.slice(0, 20)" :key="i" class="cell-result-item">
                <div class="cell-result-header">
                  <span class="cell-result-name">{{ r.name }} <span class="cell-result-sn">({{ r.sn }})</span></span>
                  <span class="cell-result-mfr">{{ r.mfr }}</span>
                </div>
                <div class="cell-result-grid">
                  <div class="cell-result-field"><span class="cell-field-label">站号</span><span class="cell-field-value">{{ r.sn || '—' }}</span></div>
                  <div class="cell-result-field"><span class="cell-field-label">厂商</span><span class="cell-field-value">{{ r.mfr || '—' }}</span></div>
                  <div class="cell-result-field"><span class="cell-field-label">经度</span><span class="cell-field-value">{{ r.lon || '—' }}</span></div>
                  <div class="cell-result-field"><span class="cell-field-label">纬度</span><span class="cell-field-value">{{ r.lat || '—' }}</span></div>
                  <div class="cell-result-field cell-field-wide"><span class="cell-field-label">地址</span><span class="cell-field-value">{{ r.addr || '—' }}</span></div>
                </div>
                <div v-if="r.cgi" class="cell-result-cell">
                  <div class="cell-cell-title">小区级参数</div>
                  <div class="cell-result-grid">
                    <div class="cell-result-field"><span class="cell-field-label">CGI</span><span class="cell-field-value">{{ r.cgi }}</span></div>
                    <div class="cell-result-field"><span class="cell-field-label">小区名</span><span class="cell-field-value">{{ r.cellName }}</span></div>
                    <div class="cell-result-field"><span class="cell-field-label">网络制式</span><span class="cell-field-value">{{ r.netType }}</span></div>
                    <div class="cell-result-field"><span class="cell-field-label">PCI</span><span class="cell-field-value">{{ r.pci }}</span></div>
                    <div class="cell-result-field"><span class="cell-field-label">频点</span><span class="cell-field-value">{{ r.earfcn }}</span></div>
                    <div class="cell-result-field"><span class="cell-field-label">带宽</span><span class="cell-field-value">{{ r.bw ? r.bw + 'MHz' : '—' }}</span></div>
                    <div class="cell-result-field"><span class="cell-field-label">TAC</span><span class="cell-field-value">{{ r.tac || '—' }}</span></div>
                    <div class="cell-result-field"><span class="cell-field-label">LCID</span><span class="cell-field-value">{{ r.lcid || '—' }}</span></div>
                  </div>
                </div>
                <div v-if="r.lat && r.lon" class="cell-result-map">
                  <a :href="`https://uri.amap.com/marker?position=${r.lon},${r.lat}`" target="_blank" class="cell-map-link">地图定位</a>
                </div>
              </div>
              <div v-if="cellLookup.results.length > 20" class="cell-more-hint">显示前20条，共{{ cellLookup.results.length }}条</div>
            </div>

            <!-- 无结果 -->
            <div v-if="cellLookup.results.length === 0 && !cellLookup.querying && cellLookup._statCount" class="cell-empty">
              未找到匹配的基站信息
            </div>
          </div>
        </div>
      </el-tab-pane>
    </el-tabs>
    <template #footer>
      <el-button @click="systemToolsDialogVisible = false" :disabled="localSpeedTest.running">关闭</el-button>
      <template v-if="systemToolsActiveTab === 'speedtest'">
        <el-button v-if="localSpeedTest.running" type="danger" @click="() => stopLocalSpeedTest()">停止</el-button>
        <el-button v-else type="primary" @click="startLocalSpeedTest">开始测速</el-button>
      </template>
      <el-button v-else-if="systemToolsActiveTab === 'rcLocal'" type="primary" :loading="rcLocal.saving" @click="saveRcLocal">保存</el-button>
      <el-button v-else-if="systemToolsActiveTab === 'hosts'" type="primary" :loading="hosts.saving" @click="saveHosts">保存</el-button>
    </template>
  </el-dialog>

  <!-- ───────── frpc 添加代理弹窗 ───────── -->
  <el-dialog v-model="frpcAddDialogVisible" title="添加代理" width="480px" destroy-on-close>
    <el-form label-width="90px" label-position="left">
      <el-form-item label="名称">
        <el-input v-model="frpcNewProxy.name" placeholder="my-proxy" />
      </el-form-item>
      <el-form-item label="类型">
        <el-select v-model="frpcNewProxy.type" style="width:100%">
          <el-option label="TCP" value="tcp" />
          <el-option label="UDP" value="udp" />
          <el-option label="HTTP" value="http" />
          <el-option label="HTTPS" value="https" />
          <el-option label="STCP" value="stcp" />
          <el-option label="SUDP" value="sudp" />
        </el-select>
      </el-form-item>
      <el-form-item label="本地 IP">
        <el-input v-model="frpcNewProxy.localIP" placeholder="127.0.0.1" />
      </el-form-item>
      <el-form-item label="本地端口">
        <el-input-number v-model="frpcNewProxy.localPort" :min="1" :max="65535" style="width:100%" />
      </el-form-item>
      <el-form-item label="远程端口">
        <el-input-number v-model="frpcNewProxy.remotePort" :min="1" :max="65535" style="width:100%" />
      </el-form-item>
      <el-form-item label="自定义域名">
        <el-input v-model="frpcNewProxy.customDomains" placeholder="可选，多个用逗号分隔" />
      </el-form-item>
      <el-form-item label="子域名">
        <el-input v-model="frpcNewProxy.subdomain" placeholder="可选" />
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="frpcAddDialogVisible = false">取消</el-button>
      <el-button type="primary" :loading="frpc.proxyAdding" @click="addFrpcProxy">添加</el-button>
    </template>
  </el-dialog>

  <!-- ───────── 已连接设备弹窗（无线 + 有线） ───────── -->
  <el-dialog
    v-model="deviceDialogVisible"
    width="min(680px, 96vw)"
    :close-on-click-modal="true"
    destroy-on-close
    class="wireless-dialog">
    <template #header>
      <div class="el-dialog__title" style="display:inline-flex;align-items:center;gap:6px;">
        已连接设备
        <el-tooltip
          content="该速率为近似值，暂未发现可用速率获取接口，MLO 和有线设备暂时无法获取速率。"
          placement="top">
          <span class="settings-help-icon">!</span>
        </el-tooltip>
      </div>
    </template>

    <div v-if="deviceListLoading" style="text-align:center;padding:32px 0;">
      <div class="loading-spinner" style="width:32px;height:32px;border-width:3px;margin:0 auto 12px;"></div>
      <p style="color:rgba(255,255,255,0.7);margin:0">正在获取设备列表...</p>
    </div>

    <div v-else-if="wirelessDeviceList.length === 0 && wiredDeviceList.length === 0"
         style="text-align:center;padding:32px 0;color:rgba(255,255,255,0.6);font-size:14px;">
      暂无连接设备
    </div>

    <template v-else>
      <!-- 无线段 -->
      <div v-if="wirelessDeviceList.length > 0" class="device-section">
        <h4 class="device-section-title">
          <span>无线</span>
          <span class="device-section-count">{{ wirelessDeviceList.length }}</span>
        </h4>
        <div class="wireless-device-list">
          <div v-for="device in wirelessDeviceList" :key="'w-' + device.mac_address" class="wireless-device-item">
            <div class="wireless-device-header">
              <span class="wireless-device-name">{{ device.hostname || '未知设备' }}</span>
              <span class="wireless-device-type-tag" :class="getDeviceTagClass(device.interface_type)">
                {{ device.interface_type }}
              </span>
            </div>
            <div class="wireless-device-info">
              <div class="wireless-info-row">
                <span class="wireless-info-label">IP 地址</span>
                <span class="wireless-info-value">{{ device.ip_address || '-' }}</span>
              </div>
              <div v-if="device.signal != null" class="wireless-info-row">
                <span class="wireless-info-label">信号</span>
                <span class="wireless-info-value" :class="signalClass(device.signal)">{{ device.signal }} dBm</span>
              </div>
              <div v-if="device.tx_rate" class="wireless-info-row">
                <span class="wireless-info-label">协商速率</span>
                <span class="wireless-info-value">{{ formatRate(device.tx_rate) }} Mbps</span>
              </div>
              <div class="wireless-info-row">
                <span class="wireless-info-label">连接时间</span>
                <span class="wireless-info-value">{{ device.access_time || '-' }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 有线段 -->
      <div v-if="wiredDeviceList.length > 0" class="device-section" :class="{ 'device-section-spaced': wirelessDeviceList.length > 0 }">
        <h4 class="device-section-title">
          <span>有线</span>
          <span class="device-section-count">{{ wiredDeviceList.length }}</span>
        </h4>
        <div class="wireless-device-list">
          <div v-for="device in wiredDeviceList" :key="'l-' + device.mac_address" class="wireless-device-item">
            <div class="wireless-device-header">
              <span class="wireless-device-name">{{ device.hostname || '未知设备' }}</span>
              <span class="wireless-device-type-tag" :class="getDeviceTagClass(device.interface_type)">
                {{ device.interface_type }}
              </span>
            </div>
            <div class="wireless-device-info">
              <div class="wireless-info-row">
                <span class="wireless-info-label">IP 地址</span>
                <span class="wireless-info-value">{{ device.ip_address || '-' }}</span>
              </div>
              <div class="wireless-info-row">
                <span class="wireless-info-label">连接时间</span>
                <span class="wireless-info-value">{{ device.access_time || '-' }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </template>

    <template #footer>
      <el-button @click="deviceDialogVisible = false">关闭</el-button>
    </template>
  </el-dialog>

</template>

<script setup lang="ts">
import ChartIcon from '@/assets/svgs/chart.svg';
import DashboardIcon from '@/assets/svgs/dashboard.svg';
import InterfaceIcon from '@/assets/svgs/interface.svg';
import InternetIcon from '@/assets/svgs/internet.svg';
import NetworkIcon from '@/assets/svgs/network.svg';
import { Refresh as RefreshIcon } from '@element-plus/icons-vue';
import axios from 'axios';
import { ElMessage, ElMessageBox, ElNotification } from 'element-plus';
import { computed, nextTick, onMounted, onUnmounted, reactive, ref, watch } from 'vue';

// interface UbusResponse<T = any> {
//   code: number;
//   msg: string;
//   result?: T;
// }

interface ZteRpcResponse {
  jsonrpc: string
  id: number
  result: [number, any]
}

interface NetInfoResult {
  [key: string]: any;
}

interface NetworkInterface {
  up: boolean;
  device?: string;
  proto?: string;
  uptime?: number;
  ipv4_address?: Array<{ address: string; mask: number }>;
  ipv6_address?: Array<{ address: string; mask: number }>;
  route?: Array<{ nexthop: string }>;
  'dns-server'?: string[];
}

interface TrafficData {
  real_tx_speed: number;
  real_rx_speed: number;
  real_tx_bytes: number;
  real_rx_bytes: number;
  real_max_tx_speed: number;
  real_max_rx_speed: number;
  total_tx_bytes: number;
  total_rx_bytes: number;
  day_tx_bytes: number;
  day_rx_bytes: number;
  month_tx_bytes: number;
  month_rx_bytes: number;
}

interface TrafficDailyRecord {
  date: string;
  rx: number;
  tx: number;
}

interface TrafficDailyData {
  interface: string;
  updated_at: number;
  today: TrafficDailyRecord;
  days: TrafficDailyRecord[];
}

interface SystemInfo {
  localtime: number;
  uptime: number;
  load: number[];
  memory: {
    total: number;
    free: number;
    shared: number;
    buffered: number;
    available: number;
    cached: number;
  };
  root: {
    total: number;
    free: number;
    used: number;
    avail: number;
  };
  tmp: {
    total: number;
    free: number;
    used: number;
    avail: number;
  };
  swap: {
    total: number;
    free: number;
  };
}

interface DeviceInfo {
  hightemp_datalimit_status: string;
  quicken_power_on: string;
  bat_online: string;
  bat_health: string;
  bat_mode: string;
  bat_low_power: string;
  bat_percent: string;
  bat_level: string;
  bat_temperature: string;
  bat_charger_connect: string;
  bat_charger_type: string;
  bat_charger_status: string;
  bat_ui_charger_type: string;
  bat_temperature_level: string;
  external_charging_flag: string;
  bat_time_to_full: string;
  bat_time_to_empty: string;
  power_adapter: string;
  device_uptime: string;
  cpuinfo: {
    name: string;
    idle: string;
    gnice?: string;
  }[];
  meminfo: {
    total: string;
    free: string;
    avaliable: string;
  };
  flashinfo: {
    filesystem: string;
    size: string;
    used: string;
    avail: string;
    use: string;
    mounted_on: string;
  }[];
}

interface CpuTemp {
  cpuss_temp: number;
}

interface SimInfo {
  values: {
    digitalcode: string;
    imei: string;
    imei2: string;
    lock_status: string;
    modem_msn: string;
    msisdn: string;
    wlan_mac_address: string;
  };
}

interface SimInfo2 {
  sim_iccid: string;
  sim_imsi: string;
  Operator: string;
}

interface WwanInfo {
  connect_fail_count: 0;
  connect_status: string;
  ipv4_address: string;
  ipv4_dev_name: string;
  ipv4_dns_prefer: string;
  ipv4_dns_standby: string;
  ipv4_gateway: string;
  ipv4_netmask: string;
  ipv6_address: string;
  ipv6_dev_name: string;
  ipv6_dns_prefer: string;
  ipv6_dns_standby: string;
  ipv6_gateway: string;
  roam_enable: number;
}

interface LanUserList {
  access_total_num: number;
  lan_num: number;
  wireless_num: number;
  offline_num: number;
  guest_num_24g: number;
  guest_num_5g: number;
  guest_num_6g: number;
}

// WiFi状态 (G5Pro适配: ra0=2.4G, rai0=5G)
interface WifiInfo {
  ra0: string
  rai0: string
  rai1: string
  wifiStatus24: boolean
  wifiStatus5: boolean
  highPerformance: boolean
}
const wifiInfo = ref<WifiInfo>({} as WifiInfo);
const wifiModeText = computed(() => wifiInfo.value.highPerformance ? '性能模式' : '省电模式')
const wifiButtonText = computed(() => wifiInfo.value.highPerformance ? '点击切换省电' : '点击切换高性能')
const wifiPsmSaving = ref(false)

interface WifiStatus {
  dfs_status: string,
  lbd_enable: string,
  load_status: string,
  main2g_authmode: string,
  main2g_ssid: string,
  main5g_authmode: string,
  main5g_ssid: string,
  mesh_deployed: string,
  mesh_deploying_status: string,
  mesh_set_status: string,
  mlo_enable: string,
  radio2: string,
  radio2_disabled: string,
  radio5: string,
  radio5_disabled: string,
  wifi_onoff: string,
  wifi_start_mode: string,
}
const wifiStatus = ref<WifiStatus>({} as WifiStatus);

interface SysVersion {
  ".anonymous": boolean,
  ".type": string,
  ".name": string,
  manufacturer: string,
  hardware_version: string,
  wa_inner_version: string,
  model_name: string,
  integrate_version: string,
  device_alias_name: string,
  imei_sv: string,
  device_market_name: string,
}
const sysVersion = ref<SysVersion>({} as SysVersion);

// USB状态
interface USBStatus {
  connect: number,
  mode: string,
  typec_cc: string,
  usb2rj45: number,
}

const usbStatus = ref<USBStatus>({} as USBStatus);

// 连接状态
interface NetAmbr {
  raw: string;
  dl: {
    value:    number;
    unit:     string;
    unit_num: number;
    unit_raw: string;
  };
  ul: {
    value:    number;
    unit:     string;
    unit_num: number;
    unit_raw: string;
  };
  qci1: number;
  qci2: number;
}
const netAmbr = ref<NetAmbr>({
  raw: '',
  dl: {
    value: 0,
    unit: '',
    unit_num: 0,
    unit_raw: ''
  },
  ul: {
    value: 0,
    unit: '',
    unit_num: 0,
    unit_raw: ''
  },
  qci1: 0,
  qci2: 0
});



// 响应式数据
const loading = ref(false);
const error = ref<string | null>(null);
const data = ref<NetInfoResult | null>(null);
const connectionOk = ref(false);
const connectionLoaded = ref(false);
const lanData = ref<NetworkInterface>({} as NetworkInterface);
const wanData = ref<NetworkInterface>({} as NetworkInterface);
const wan6Data = ref<NetworkInterface>({} as NetworkInterface);
const trafficData = ref<TrafficData>({} as TrafficData);
const trafficDaily = ref<TrafficDailyData>({
  interface: '',
  updated_at: 0,
  today: { date: '', rx: 0, tx: 0 },
  days: [],
});
const trafficDailyRows = computed(() => [...trafficDaily.value.days].reverse());
const deviceInfo = ref<DeviceInfo>({} as DeviceInfo);
const cpuTemp = ref<CpuTemp>({} as CpuTemp);
const simInfo = ref<SimInfo>({} as SimInfo);
const simInfo2 = ref<SimInfo2>({} as SimInfo2);
const wwanInfo = ref<WwanInfo>({} as WwanInfo);
const lanUserList = ref<LanUserList>({} as LanUserList);
const networkType = computed(() => {
  const val = d.value?.network_type;
  if (
    val?.includes('NR') ||
    val?.includes('5G') ||
    val?.includes('SA') ||
    val?.includes('NSA') ||
    val?.includes('ENDC')
  )
    return '5G';
  if (val?.includes('4G') || val?.includes('LTE')) return '4G';
  if (val?.includes('HSPA')) return 'H+';
  if (val?.includes('3G')) return '3G';
  return '';
});
const currentActiveBands = computed(() => {
  const val = networkType.value != '5G' ? data.value?.lteca : data.value?.nrca;
  if (!val) return null;
  const list = (val as string).split(';').filter((el) => el);
  if (list.length == 0) return null;
  if (networkType.value != '5G' && list.length == 1) return null;

  const res = list
    .map((item) =>
      networkType.value != '5G'
        ? item[1]
          ? item.split(',')[1]
          : ''
        : item[3]
        ? 'N' + item.split(',')[3]
        : ''
    )
    .join(', ')
    .replace(/,/g, ',');
  return res;
});

function formatSpeedUnit(unit?: string) {
  if (!unit) return '';

  const u = unit.toLowerCase();

  if (u.includes('mbps')) return 'M';
  if (u.includes('kbps')) return 'K';
  if (u.includes('bps')) return 'B';

  return unit;
}

const is5GA = computed(() => {
  if (!currentActiveBands.value) return false;
  return currentActiveBands.value.split(',').length >= 2;
});

// 自动刷新控制
const autoRefresh = ref(true);
const refreshInterval = ref(3000);
const refreshInterval2 = ref(10000);
let refreshTimer: number | null = null;
let refreshTimer2: number | null = null;

// session 固定值（未登录）
const SESSION_ID = '00000000000000000000000000000000'

// 网络制式选择（5G/4G、5G SA、5G NSA、4G）
const netSelectOptions = [
  { value: 'WL_AND_5G',  label: '5G/4G/3G' },
  { value: 'Only_5G',    label: '5G SA' },
  { value: 'LTE_AND_5G', label: '5G NSA' },
  { value: 'WCDMA_AND_LTE', label: '4G/3G' },
  { value: 'Only_LTE',   label: '4G LTE' },
  { value: 'Only_WCDMA', label: '3G' },
]
const lteBandOptions = [1,2,3,4,5,7,8,18,19,20,26,28,29,32,34,38,39,40,41,42,43,48,66,71];
const nrBandOptions = [1,2,3,5,7,8,18,20,26,28,29,38,40,41,48,66,71,75,77,78,79];
const wifiTxPowerOptions = [
  { value: 40, label: '近距离' },
  { value: 80, label: '中距离' },
  { value: 100, label: '远距离' },
];

type NetworkApplyTarget = '' | 'airplane' | 'mode' | 'lteBand' | 'nrBand' | 'lteCell' | 'nrCell';
type WifiApplyTarget = '' | 'radio24' | 'radio5' | 'psm' | 'txpower' | 'country' | 'thermal' | 'settings' | 'all' | 'mlo' | 'lbd' | 'beamforming';

interface DeviceSettings {
  wifi24_enabled?: boolean;
  wifi5_enabled?: boolean;
  wifi_txpower: string;
  wifi24_txpower: string;
  wifi5_txpower: string;
  wifi_country: string;
  wifi24_country: string;
  wifi5_country: string;
  wifi_performance: string;
}

const networkSettingsDialogVisible = ref(false);
const wifiSettingsDialogVisible = ref(false);
const networkApplying = ref<NetworkApplyTarget>('');
const wifiSettingsSaving = ref<WifiApplyTarget>('');
const thermalLoading = ref(false);

const networkForm = reactive({
  net_select: '',
  lte_bands: [] as number[],
  nr_bands: [] as number[],
  lock_lte_pci: '',
  lock_lte_earfcn: '',
  lock_nr_pci: '',
  lock_nr_earfcn: '',
  lock_nr_band: '',
});

const airplaneMode = reactive({
  enabled: false,
  loading: false,
  status: '',
});

const wifiForm = reactive({
  high_performance: false,
  wifi24_enabled: false,
  wifi5_enabled: false,
  txpower: 100,
  country: '',
  thermal_disabled: false,
  mlo: false,
  lbd: true,
  beamforming: true,
});

function normalizeWifiTxPower(value: unknown): number {
  const n = Number(value);
  return wifiTxPowerOptions.some(item => item.value === n) ? n : 100;
}

const networkSettingsSummary = computed(() => {
  if (airplaneMode.enabled) return '飞行模式';
  const opt = netSelectOptions.find(item => item.value === (networkForm.net_select || d.value?.net_select));
  return opt?.label || '点击配置';
});

const wifiSettingsSummary = computed(() => {
  return wifiSettingsSaving.value ? '应用中...' : `${wifiInfo.value.wifiStatus24 ? '2.4G开' : '2.4G关'} / ${wifiInfo.value.wifiStatus5 ? '5G开' : '5G关'}`;
});

type SystemToolsTab = 'speedtest' | 'sms' | 'rcLocal' | 'frpc' | 'tailscale' | 'simswitch' | 'hosts' | 'cell';

interface SmsMessage {
  id: number;
  number: string;
  date: string;
  content: string;
  raw_hex: string;
  tag: string;
  mem_store: string;
}

const systemToolsDialogVisible = ref(false);
const systemToolsActiveTab = ref<SystemToolsTab>('speedtest');
let localSpeedTestWorkers: Worker[] = [];
// 当前速度按固定节拍采样的定时器（见 startLocalSpeedTest 里的 sampleTick）
let localSpeedTestSampleTimer: number | null = null;
function clearSpeedSampleTimer() {
  if (localSpeedTestSampleTimer != null) {
    clearInterval(localSpeedTestSampleTimer);
    localSpeedTestSampleTimer = null;
  }
}
// 默认测速源：原神 PC 包下载直链；由后端代理下载以绕开浏览器 CORS。
const TRAFFIC_SPEEDTEST_DEFAULT_URL = 'https://autopatchcn.yuanshen.com/client_app/download/pc_zip/20211117173857_8JkfDHNPmqKi67qR/YuanShen_2.3.0.zip';
const TRAFFIC_SPEEDTEST_URL_STORAGE_KEY = 'trafficSpeedTestUrl';
const TRAFFIC_SPEEDTEST_THREADS_STORAGE_KEY = 'trafficSpeedTestThreads';
const TRAFFIC_SPEEDTEST_LOOP_STORAGE_KEY = 'trafficSpeedTestLoop';
const localSpeedTest = reactive({
  running: false,
  url: localStorage.getItem(TRAFFIC_SPEEDTEST_URL_STORAGE_KEY) || TRAFFIC_SPEEDTEST_DEFAULT_URL,
  threads: normalizeSpeedTestThreads(localStorage.getItem(TRAFFIC_SPEEDTEST_THREADS_STORAGE_KEY)),
  loop: localStorage.getItem(TRAFFIC_SPEEDTEST_LOOP_STORAGE_KEY) === '1',
  activeThreads: 0,
  progress: 0,
  currentSpeed: '-- Mbps',
  avgSpeed: '-- Mbps',
  downloaded: '0 MB',
  elapsed: '0.00 秒',
  message: '',
});

const localSpeedTestSummary = computed(() => {
  return localSpeedTest.avgSpeed !== '-- Mbps' ? localSpeedTest.avgSpeed : '未配置';
});

const smsForward = reactive({
  barkEnabled: false,
  barkUrl: '',
  barkGroup: '',
  tgEnabled: false,
  tgBotToken: '',
  tgChatId: '',
  wecomEnabled: false,
  wecomWebhook: '',
  plusEnabled: false,
  plusToken: '',
  plusTopic: '',
  plusTemplate: 'html',
  lastId: 0,
  running: false,
  autostartEnabled: false,
  pollInterval: 3,
  loading: false,
  forwarding: false,
  configSaving: false,
  controlChanging: false,
  autostartChanging: false,
  sentCount: 0,
  lastError: '',
  status: '',
});
const smsMessages = ref<SmsMessage[]>([]);

const rcLocal = reactive({
  loading: false,
  saving: false,
  loaded: false,
  content: '',
  status: '',
});

// ── Hosts 管理 ──
const PRESET_ZTE_BLOCK = `# --- ZTE 系统更新 / 遥测 屏蔽 (按需删改) ---
127.0.0.1  ctm.zte.com.cn
127.0.0.1  report.server.nubia.cn
127.0.0.1  www.myzte.cn
127.0.0.1  myzte.cn
127.0.0.1  ztedevice.com
127.0.0.1  rot-dispatch-asia.ztesmarthome.com
127.0.0.1  ztesmarthome.com
127.0.0.1  zx.zte.com.cn
127.0.0.1  ztems.com
127.0.0.1  seecom.com.cn
127.0.0.1  ufi.seecom.com.cn
127.0.0.1  dmcn.ztems.com
# --- end ZTE block ---
`;
const PRESET_HOSTS_SKELETON = `127.0.0.1 localhost OpenWrt

::1     localhost ip6-localhost ip6-loopback
ff02::1 ip6-allnodes
ff02::2 ip6-allrouters
`;
const hosts = reactive({
  loading: false,
  saving: false,
  loaded: false,
  content: '',
  lines: 0,
  entries: 0,
  hasBackup: false,
  backupSize: 0,
  dnsmasq: false,
  writable: true,
  status: '',
});

// ── 小区基站查询（隐藏功能，连点运行时间5次解锁）──
const cellLookupUnlocked = ref(false);
const cellLookup = reactive({
  loading: false,
  saving: false,
  dataLoaded: false,
  status: '',
  uploadProgress: 0,
  uploadText: '',
  activeQueryTab: 'cgi' as 'cgi' | 'pci' | 'sn' | 'name' | 'auto',
  // 查询输入
  cgiInput: '',
  pciInput: '',
  earfcnInput: '',
  snInput: '',
  nameInput: '',
  // 查询结果
  results: [] as any[],
  deviceInfo: null as any,
  querying: false,
  // 内部数据
  _S: null as any[] | null,
  _C: null as any[] | null,
  _P: null as Record<string, number[]> | null,
  _Sm: null as Record<string, any> | null,
  _E: null as Record<string, number> | null,
  _statCount: '',
});

// ── frpc 内网穿透 ──
const frpc = reactive({
  installed: false,
  running: false,
  pid: 0,
  version: '',
  apiReachable: false,
  apiAddr: '',
  autostartEnabled: false,
  configExists: false,
  loading: false,
  controlLoading: false,
  configSaving: false,
  autostartChanging: false,
  proxies: [] as any[],
  proxiesLoading: false,
  proxyAdding: false,
  remoteVersion: '',
  configContent: '',
});
const frpcInstallProgress = reactive({ state: 'idle', msg: '', percent: 0, stage: '' });

const frpcAddDialogVisible = ref(false);
const frpcNewProxy = reactive({
  name: '',
  type: 'tcp',
  localIP: '127.0.0.1',
  localPort: 80,
  remotePort: 0,
  customDomains: '',
  subdomain: '',
});

const systemToolsSummary = computed(() => {
  if (localSpeedTest.running) return '测速中...';
  if (smsForward.running) return '短信监听中';
  return localSpeedTestSummary.value;
});

// 速度曲线采样点：t=首字节起的经过秒数（横轴），v=瞬时速度 Mbps（纵轴）
const speedCurve = ref<{ t: number; v: number }[]>([]);
const SPEED_CHART_W = 300;
const SPEED_CHART_H = 90;
const SPEED_CURVE_MAX_POINTS = 600;   // 循环测速时只保留最近这么多点（约 150s）

// CPU 温度历史采样点：t=时间戳（横轴），v=温度 °C（纵轴）
const cpuTempCurve = ref<{ t: number; v: number }[]>([]);
const TEMP_CHART_W = 300;
const TEMP_CHART_H = 90;
const TEMP_CURVE_MAX_POINTS = 300;   // 保留最近 300 个点（约 5 分钟 @ 1s 刷新）
const speedChart = computed(() => {
  const data = speedCurve.value;
  const n = data.length;
  // ── 纵轴（速度）：漂亮刻度，随峰值变化 ──
  let max = 0;
  for (const p of data) if (p.v > max) max = p.v;
  const yStep = niceStep(max > 0 ? max : 1, 4);
  const niceMax = Math.max(yStep, Math.ceil((max > 0 ? max : 1) / yStep) * yStep);
  const ygrid: { y: number; label: string }[] = [];
  for (let v = 0; v <= niceMax + yStep * 1e-6; v += yStep) {
    ygrid.push({ y: +(SPEED_CHART_H - (v / niceMax) * SPEED_CHART_H).toFixed(2), label: fmtAxis(v) });
  }
  if (n === 0) return { points: '', area: '', max: 0, niceMax, ygrid, xgrid: [], hasData: false };

  // ── 横轴（时间）：用样本实际经过秒数，漂亮时间刻度随时长增长/滚动 ──
  const tMin = data[0].t;
  const tMax = data[n - 1].t;
  const span = tMax - tMin;
  const xOf = (t: number) => (span > 0 ? ((t - tMin) / span) * SPEED_CHART_W : 0);
  const xgrid: { x: number; xPct: number; label: string }[] = [];
  if (span > 0) {
    const xStep = niceStep(span, 6);
    for (let t = Math.ceil(tMin / xStep) * xStep; t <= tMax + xStep * 1e-6; t += xStep) {
      const x = xOf(t);
      xgrid.push({ x: +x.toFixed(2), xPct: +((x / SPEED_CHART_W) * 100).toFixed(2), label: fmtTime(t, tMin) });
    }
  }

  // ── 曲线 ──
  let points = '';
  for (let i = 0; i < n; i++) {
    points += (i ? ' ' : '') + xOf(data[i].t).toFixed(1) + ',' + (SPEED_CHART_H - (data[i].v / niceMax) * SPEED_CHART_H).toFixed(1);
  }
  const area = n > 1 ? `0,${SPEED_CHART_H} ${points} ${SPEED_CHART_W},${SPEED_CHART_H}` : '';
  return { points, area, max, niceMax, ygrid, xgrid, hasData: n > 1 };
});

const cpuTempChart = computed(() => {
  const data = cpuTempCurve.value;
  const n = data.length;
  // ── 纵轴（温度）：固定范围 30~100°C，漂亮刻度 ──
  const tMinFixed = 30;
  const tMaxFixed = 100;
  const yRange = tMaxFixed - tMinFixed;
  const yStep = niceStep(yRange, 4);
  const niceMax = tMaxFixed;
  const ygrid: { y: number; label: string }[] = [];
  for (let v = tMinFixed; v <= niceMax + yStep * 1e-6; v += yStep) {
    ygrid.push({ y: +(TEMP_CHART_H - ((v - tMinFixed) / yRange) * TEMP_CHART_H).toFixed(2), label: fmtAxis(v) });
  }
  if (n === 0) return { points: '', area: '', max: 0, niceMax, ygrid, xgrid: [], hasData: false };

  // ── 横轴（时间）：用样本实际时间戳，漂亮时间刻度 ──
  const tMin = data[0].t;
  const tMax = data[n - 1].t;
  const span = tMax - tMin;
  const xOf = (t: number) => (span > 0 ? ((t - tMin) / span) * TEMP_CHART_W : 0);
  const xgrid: { x: number; xPct: number; label: string }[] = [];
  if (span > 0) {
    const xStep = niceStep(span, 6);
    for (let t = Math.ceil(tMin / xStep) * xStep; t <= tMax + xStep * 1e-6; t += xStep) {
      const x = xOf(t);
      xgrid.push({ x: +x.toFixed(2), xPct: +((x / TEMP_CHART_W) * 100).toFixed(2), label: fmtTime(t, tMin) });
    }
  }

  // ── 曲线 ──
  let points = '';
  for (let i = 0; i < n; i++) {
    const yVal = Math.max(tMinFixed, Math.min(tMaxFixed, data[i].v));
    points += (i ? ' ' : '') + xOf(data[i].t).toFixed(1) + ',' + (TEMP_CHART_H - ((yVal - tMinFixed) / yRange) * TEMP_CHART_H).toFixed(1);
  }
  const area = n > 1 ? `0,${TEMP_CHART_H} ${points} ${TEMP_CHART_W},${TEMP_CHART_H}` : '';
  const max = data.reduce((m, p) => Math.max(m, p.v), 0);
  const min = data.reduce((m, p) => Math.min(m, p.v), Infinity);
  const avg = data.reduce((s, p) => s + p.v, 0) / n;
  return { points, area, max, min: min === Infinity ? 0 : min, avg, niceMax, ygrid, xgrid, hasData: n > 1 };
});

// 坐标轴“漂亮”步进：把范围分成约 ticks 段，步进取 1/2/5×10^n
function niceStep(range: number, ticks: number): number {
  const raw = range / ticks;
  if (!Number.isFinite(raw) || raw <= 0) return 1;
  const base = Math.pow(10, Math.floor(Math.log10(raw)));
  const f = raw / base;
  const nf = f < 1.5 ? 1 : f < 3 ? 2 : f < 7 ? 5 : 10;
  return nf * base;
}
function fmtAxis(v: number): string {
  if (v <= 0) return '0';
  return Number.isInteger(v) ? String(v) : v.toFixed(1);
}
function fmtTime(v: number, tMin: number): string {
  // 显示相对于起始时间的秒数，如 0s, 60s, 120s
  const rel = Math.round(v - tMin);
  if (rel < 60) return rel + 's';
  if (rel < 3600) return Math.floor(rel / 60) + 'm';
  return Math.floor(rel / 3600) + 'h';
}

function openSystemToolsDialog(tab: SystemToolsTab = 'speedtest') {
  systemToolsActiveTab.value = tab;
  systemToolsDialogVisible.value = true;
  if (tab === 'tailscale') { refreshTsStatus() }
  if (tab === 'simswitch') { refreshSimStatus() }
  if (tab === 'sms') {
    loadSmsForwardStatus();
  }
  if (tab === 'sms' && smsMessages.value.length === 0) {
    loadSmsMessages();
  }
  if (tab === 'rcLocal' && !rcLocal.loaded) {
    loadRcLocal();
  }
}

async function loadSmsMessages() {
  smsForward.loading = true;
  try {
    const res = await axios.get('/api/system/sms');
    if (res.data.code !== 0) {
      ElMessage.error(res.data.msg || '读取短信失败');
      return;
    }
    smsMessages.value = res.data.data?.messages || [];
  } catch (e: any) {
    ElMessage.error('读取短信失败: ' + (e?.message ?? e));
  } finally {
    smsForward.loading = false;
  }
}

function validateSmsForwardTarget() {
  if (!smsForward.barkEnabled && !smsForward.tgEnabled && !smsForward.wecomEnabled && !smsForward.plusEnabled) {
    ElMessage.warning('请至少启用一个推送渠道');
    return false;
  }
  if (smsForward.barkEnabled && !String(smsForward.barkUrl || '').trim()) {
    ElMessage.warning('请填写 Bark 地址');
    return false;
  }
  if (smsForward.tgEnabled && (!String(smsForward.tgBotToken || '').trim() || !String(smsForward.tgChatId || '').trim())) {
    ElMessage.warning('请填写 TG Bot Token 和 Chat ID');
    return false;
  }
  return true;
}

async function loadSmsForwardStatus() {
  try {
    const res = await axios.get('/api/system/sms-forward/status');
    if (res.data.code !== 0) {
      smsForward.status = res.data.msg || '读取短信转发状态失败';
      return;
    }
    const data = res.data.data || {};
    const config = data.config || {};
    smsForward.barkEnabled = !!config.bark_enabled;
    smsForward.barkUrl = config.bark_url || '';
    smsForward.barkGroup = config.bark_group || '';
    smsForward.tgEnabled = !!config.tg_enabled;
      smsForward.tgBotToken = config.tg_bot_token || '';
      smsForward.tgChatId = config.tg_chat_id || '';
      smsForward.wecomEnabled = !!config.wecom_enabled;
      smsForward.wecomWebhook = config.wecom_webhook || '';
      smsForward.plusEnabled = !!config.plus_enabled;
      smsForward.plusToken = config.plus_token || '';
      smsForward.plusTopic = config.plus_topic || '';
      smsForward.plusTemplate = config.plus_template || 'html';
      smsForward.lastId = Number(data.last_id || config.last_id || 0);
    smsForward.running = !!data.running;
    smsForward.autostartEnabled = !!data.autostart_enabled;
    smsForward.pollInterval = Number(data.poll_interval || 3);
    smsForward.sentCount = Number(data.sent_count || 0);
    smsForward.lastError = data.last_error || '';
    smsForward.status = smsForward.lastError
      ? `后台监听异常：${smsForward.lastError}`
      : (smsForward.running ? `后台监听中，已推送 ${smsForward.sentCount} 次` : '后台监听未开启');
  } catch (e: any) {
    smsForward.status = '读取短信转发状态失败: ' + (e?.message ?? e);
  }
}

async function saveSmsForwardConfig(showMessage = true) {
  if (!validateSmsForwardTarget()) return false;
  smsForward.configSaving = true;
  try {
    const res = await axios.put('/api/system/sms-forward/config', {
      bark_enabled: smsForward.barkEnabled,
      bark_url: smsForward.barkUrl,
      bark_group: smsForward.barkGroup,
      tg_enabled: smsForward.tgEnabled,
      tg_bot_token: smsForward.tgBotToken,
      tg_chat_id: smsForward.tgChatId,
      wecom_enabled: smsForward.wecomEnabled,
      wecom_webhook: smsForward.wecomWebhook,
      plus_enabled: smsForward.plusEnabled,
      plus_token: smsForward.plusToken,
      plus_topic: smsForward.plusTopic,
      plus_template: smsForward.plusTemplate,
      last_id: smsForward.lastId,
    });
    if (res.data.code !== 0) {
      smsForward.status = res.data.msg || '保存短信转发配置失败';
      ElMessage.error(smsForward.status);
      return false;
    }
    if (showMessage) ElMessage.success('短信转发配置已保存');
    await loadSmsForwardStatus();
    return true;
  } catch (e: any) {
    smsForward.status = '保存短信转发配置失败: ' + (e?.message ?? e);
    ElMessage.error(smsForward.status);
    return false;
  } finally {
    smsForward.configSaving = false;
  }
}

async function forwardSms(onlyLatest: boolean) {
  if (!validateSmsForwardTarget()) return;
  smsForward.forwarding = true;
  smsForward.status = onlyLatest ? '正在发送最新短信...' : '正在检查新短信...';
  try {
    const res = await axios.post('/api/system/sms/forward', {
      bark_enabled: smsForward.barkEnabled,
      bark_url: smsForward.barkUrl,
      bark_group: smsForward.barkGroup,
      tg_enabled: smsForward.tgEnabled,
      tg_bot_token: smsForward.tgBotToken,
      tg_chat_id: smsForward.tgChatId,
      wecom_enabled: smsForward.wecomEnabled,
      wecom_webhook: smsForward.wecomWebhook,
      plus_enabled: smsForward.plusEnabled,
      plus_token: smsForward.plusToken,
      plus_topic: smsForward.plusTopic,
      plus_template: smsForward.plusTemplate,
      last_id: onlyLatest ? 0 : smsForward.lastId,
      only_latest: onlyLatest,
    });
    const data = res.data.data || {};
    if (Array.isArray(data.messages) && data.messages.length > 0) {
      smsMessages.value = data.messages.concat(smsMessages.value.filter(existing => !data.messages.some((m: SmsMessage) => m.id === existing.id)));
    }
    if (typeof data.latest_id === 'number') {
      smsForward.lastId = data.latest_id;
    }
    if (res.data.code !== 0) {
      smsForward.status = res.data.msg || '短信转发失败';
      ElMessage.error(smsForward.status);
      return;
    }
    smsForward.status = `已发送 ${data.sent || 0} 次推送`;
  } catch (e: any) {
    smsForward.status = '短信转发失败: ' + (e?.message ?? e);
    ElMessage.error(smsForward.status);
  } finally {
    smsForward.forwarding = false;
  }
}

function forwardLatestSms() {
  return forwardSms(true);
}

async function setSmsForwardRunning(enabled: boolean) {
  smsForward.controlChanging = true;
  try {
    if (enabled) {
      const saved = await saveSmsForwardConfig(false);
      if (!saved) {
        smsForward.running = false;
        return;
      }
    }
    const res = await axios.post('/api/system/sms-forward/control', { action: enabled ? 'start' : 'stop' });
    if (res.data.code !== 0) {
      smsForward.running = !enabled;
      smsForward.status = res.data.msg || '设置后台监听失败';
      ElMessage.error(smsForward.status);
      return;
    }
    smsForward.running = enabled;
    ElMessage.success(enabled ? '已开启后台短信监听' : '已停止后台短信监听');
    await loadSmsForwardStatus();
  } catch (e: any) {
    smsForward.running = !enabled;
    smsForward.status = '设置后台监听失败: ' + (e?.message ?? e);
    ElMessage.error(smsForward.status);
  } finally {
    smsForward.controlChanging = false;
  }
}

async function setSmsForwardAutostart(enabled: boolean) {
  smsForward.autostartChanging = true;
  try {
    if (enabled) {
      const saved = await saveSmsForwardConfig(false);
      if (!saved) {
        smsForward.autostartEnabled = false;
        return;
      }
    }
    const res = await axios.post('/api/system/sms-forward/autostart', { enabled });
    if (res.data.code !== 0) {
      smsForward.autostartEnabled = !enabled;
      smsForward.status = res.data.msg || '设置开机自启失败';
      ElMessage.error(smsForward.status);
      return;
    }
    smsForward.autostartEnabled = enabled;
    ElMessage.success(enabled ? '已开启开机自启' : '已关闭开机自启');
    await loadSmsForwardStatus();
  } catch (e: any) {
    smsForward.autostartEnabled = !enabled;
    smsForward.status = '设置开机自启失败: ' + (e?.message ?? e);
    ElMessage.error(smsForward.status);
  } finally {
    smsForward.autostartChanging = false;
  }
}

async function loadRcLocal() {
  rcLocal.loading = true;
  rcLocal.status = '';
  try {
    const res = await axios.get('/api/system/rc-local');
    if (res.data.code !== 0) {
      rcLocal.status = res.data.msg || '读取 rc.local 失败';
      ElMessage.error(rcLocal.status);
      return;
    }
    rcLocal.content = res.data.data?.content || '';
    rcLocal.loaded = true;
  } catch (e: any) {
    rcLocal.status = '读取 rc.local 失败: ' + (e?.message ?? e);
    ElMessage.error(rcLocal.status);
  } finally {
    rcLocal.loading = false;
  }
}

async function saveRcLocal() {
  rcLocal.saving = true;
  rcLocal.status = '正在保存...';
  try {
    const res = await axios.put('/api/system/rc-local', { content: rcLocal.content });
    if (res.data.code !== 0) {
      rcLocal.status = res.data.msg || '保存失败';
      ElMessage.error(rcLocal.status);
      return;
    }
    rcLocal.status = '保存成功';
    ElMessage.success('rc.local 已保存');
  } catch (e: any) {
    rcLocal.status = '保存失败: ' + (e?.message ?? e);
    ElMessage.error(rcLocal.status);
  } finally {
    rcLocal.saving = false;
  }
}

// ── Hosts 管理 ──
async function loadHosts() {
  hosts.loading = true;
  hosts.status = '';
  try {
    const res = await axios.get('/api/system/hosts');
    if (res.data.code !== 0) throw new Error(res.data.msg);
    const d = res.data.data;
    hosts.content = d.content || '';
    hosts.lines = d.lines || 0;
    hosts.entries = d.entries || 0;
    hosts.hasBackup = !!d.has_backup;
    hosts.backupSize = d.backup_size || 0;
    hosts.dnsmasq = !!d.dnsmasq;
    hosts.writable = d.writable !== false;
    hosts.loaded = true;
  } catch (e: any) {
    hosts.status = '读取 hosts 失败: ' + (e?.message ?? e);
    ElMessage.error(hosts.status);
  } finally {
    hosts.loading = false;
  }
}

async function saveHosts() {
  hosts.saving = true;
  hosts.status = '正在保存...';
  try {
    const res = await axios.put('/api/system/hosts', { content: hosts.content });
    if (res.data.code !== 0) throw new Error(res.data.msg);
    hosts.status = '保存成功（已自动备份）';
    ElMessage.success('Hosts 已保存');
    await loadHosts();
  } catch (e: any) {
    hosts.status = '保存失败: ' + (e?.message ?? e);
    ElMessage.error(hosts.status);
  } finally {
    hosts.saving = false;
  }
}

async function saveAndReloadDns() {
  hosts.saving = true;
  hosts.status = '正在保存并刷新 DNS...';
  try {
    const saveRes = await axios.put('/api/system/hosts', { content: hosts.content });
    if (saveRes.data.code !== 0) throw new Error(saveRes.data.msg);
    const reloadRes = await axios.post('/api/system/hosts/reload-dns');
    if (reloadRes.data.code !== 0) throw new Error(reloadRes.data.msg);
    hosts.status = '保存成功，DNS 已刷新: ' + (reloadRes.data.msg || '');
    ElMessage.success('Hosts 已保存，DNS 已刷新');
    await loadHosts();
  } catch (e: any) {
    hosts.status = '操作失败: ' + (e?.message ?? e);
    ElMessage.error(hosts.status);
  } finally {
    hosts.saving = false;
  }
}

async function restoreHosts() {
  try {
    await ElMessageBox.confirm('从备份恢复 /etc/hosts？当前内容将被覆盖。', '确认', { type: 'warning' });
  } catch {
    return;
  }
  hosts.saving = true;
  hosts.status = '正在恢复...';
  try {
    const res = await axios.post('/api/system/hosts/restore');
    if (res.data.code !== 0) throw new Error(res.data.msg);
    hosts.status = '已从备份恢复';
    ElMessage.success('Hosts 已从备份恢复');
    await loadHosts();
  } catch (e: any) {
    hosts.status = '恢复失败: ' + (e?.message ?? e);
    ElMessage.error(hosts.status);
  } finally {
    hosts.saving = false;
  }
}

function appendZteBlock() {
  const cur = hosts.content || '';
  const suffix = cur.endsWith('\n') ? '' : '\n';
  hosts.content = cur + suffix + PRESET_ZTE_BLOCK;
  ElMessage.info('已追加 ZTE 屏蔽规则，需点保存生效');
}

function resetHostsSkeleton() {
  ElMessageBox.confirm('重置为骨架（仅保留 localhost）？文本框将被替换。', '确认', { type: 'warning' })
    .then(() => {
      hosts.content = PRESET_HOSTS_SKELETON;
      ElMessage.info('已重置，需点保存生效');
    })
    .catch(() => {});
}

// ══════════════════════════════════════════
// 小区基站查询（连点运行时间5次解锁）
// ══════════════════════════════════════════
const MFR_LIST = ['华为', '诺基亚', '未知', '中兴'];
const NET_TYPE_LIST = ['SA', 'NSA', 'LTE', 'TDD', 'FDD'];

// ── 解析数据 ──
function parseCellData(text: string) {
  const data = JSON.parse(text);
  const S = data.S as any[];
  const C = data.C as any[];
  const P = data.P as Record<string, number[]>;
  const Sm: Record<string, any> = {};
  for (const s of S) Sm[s[0]] = s;
  // 从 C 构建 CGI 索引
  const E: Record<string, number> = {};
  for (let i = 0; i < C.length; i++) {
    const c = C[i];
    E[c[0] + '-' + c[2] + '-' + c[1]] = i;
  }
  cellLookup._S = S;
  cellLookup._C = C;
  cellLookup._P = P;
  cellLookup._Sm = Sm;
  cellLookup._E = E;
  cellLookup._statCount = `${S.length} 个基站, ${C.length} 个小区`;
}

// ── 加载数据 ──
async function loadCellLookupData() {
  cellLookup.loading = true;
  cellLookup.status = '正在检查数据...';
  try {
    const res = await axios.get('/api/system/cell-lookup/status');
    if (res.data.code !== 0) throw new Error(res.data.msg);
    const d = res.data.data;
    if (!d.exists) {
      cellLookup.dataLoaded = false;
      cellLookup.status = '<span style="color:#ffb74d">数据未加载，请先上传数据文件</span>';
      return;
    }
    cellLookup.status = `数据文件: ${d.size_text}，正在加载...`;
    // 获取 gz 文件（需要带认证 token）
    const resp = await fetch('/api/system/cell-lookup/data', {
      headers: { Authorization: localStorage.getItem('token') ?? '' },
    });
    if (!resp.ok) throw new Error(`HTTP ${resp.status}`);
    const buf = await resp.arrayBuffer();
    // DecompressionStream 解压
    if (typeof DecompressionStream !== 'undefined') {
      const blob = new Blob([buf]);
      const ds = new DecompressionStream('gzip');
      const stream = blob.stream().pipeThrough(ds);
      const text = await new Response(stream).text();
      if (text && text.length > 100) {
        parseCellData(text);
        cellLookup.dataLoaded = true;
        cellLookup.status = `<span style="color:#81c784">已加载 ${cellLookup._statCount}，可查询</span>`;
      } else {
        throw new Error('解压后内容为空');
      }
    } else {
      throw new Error('浏览器不支持 DecompressionStream');
    }
  } catch (e: any) {
    cellLookup.dataLoaded = false;
    cellLookup.status = `<span style="color:#f44336">加载失败: ${e?.message ?? e}</span>`;
  } finally {
    cellLookup.loading = false;
  }
}

// ── 构建小区结果 ──
function buildCellResult(cellIdx: number): any {
  if (!cellLookup._C || !cellLookup._Sm) return null;
  const c = cellLookup._C[cellIdx];
  if (!c) return null;
  const enbid = c[2];
  const sta = cellLookup._Sm[enbid];
  if (!sta) return null;
  const cgi = '460-' + c[0] + '-' + c[2] + '-' + c[1];
  let addr = sta[5] || '';
  if (addr) addr = '上海市' + addr;
  return {
    sn: String(enbid), name: sta[1] || '未知', mfr: MFR_LIST[sta[2]] || '未知',
    lon: sta[3] ? String(sta[3]) : '', lat: sta[4] ? String(sta[4]) : '',
    addr, cgi, cellName: (sta[1] || '') + '_' + c[1],
    pci: c[3], earfcn: c[4], tac: c[5], bw: c[6], lcid: c[7],
    netType: NET_TYPE_LIST[c[8]] || '',
  };
}

// ── 查询函数 ──
function lookupCGI(cgi: string): any[] {
  if (!cellLookup._E) return [];
  const parts = cgi.trim().split(/[-,]/);
  if (parts.length >= 4) {
    const key = parts[1].trim() + '-' + parts[2].trim() + '-' + parts[3].trim();
    const idx = cellLookup._E[key];
    if (idx !== undefined) {
      const r = buildCellResult(idx);
      return r ? [r] : [];
    }
  }
  return [];
}

function lookupPCI(pci: string, earfcn: string): any[] {
  if (!cellLookup._P) return [];
  const key = String(pci).trim() + '_' + String(earfcn).trim();
  const indices = cellLookup._P[key];
  if (!indices) return [];
  const results: any[] = [];
  for (const i of indices) {
    const r = buildCellResult(i);
    if (r) results.push(r);
  }
  return results;
}

function lookupSN(sn: string): any[] {
  if (!cellLookup._Sm) return [];
  const sta = cellLookup._Sm[String(sn).trim()];
  if (!sta) return [];
  let addr = sta[5] || '';
  if (addr) addr = '上海市' + addr;
  return [{
    sn: String(sn), name: sta[1] || '未知', mfr: MFR_LIST[sta[2]] || '未知',
    lon: sta[3] ? String(sta[3]) : '', lat: sta[4] ? String(sta[4]) : '',
    addr, cgi: '', cellName: '', pci: '', earfcn: '', tac: '', bw: '', lcid: '', netType: '',
  }];
}

function lookupName(name: string): any[] {
  if (!cellLookup._Sm) return [];
  const q = name.trim().toLowerCase();
  const results: any[] = [];
  for (const sn in cellLookup._Sm) {
    if ((cellLookup._Sm[sn][1] || '').toLowerCase().indexOf(q) >= 0) {
      const sta = cellLookup._Sm[sn];
      let addr = sta[5] || '';
      if (addr) addr = '上海市' + addr;
      results.push({
        sn, name: sta[1] || '未知', mfr: MFR_LIST[sta[2]] || '未知',
        lon: sta[3] ? String(sta[3]) : '', lat: sta[4] ? String(sta[4]) : '',
        addr, cgi: '', cellName: '', pci: '', earfcn: '', tac: '', bw: '', lcid: '', netType: '',
      });
      if (results.length >= 30) break;
    }
  }
  return results;
}

function lookupCellID(cid: string): any[] {
  const cidNum = parseInt(cid);
  if (isNaN(cidNum) || !cellLookup._E) return [];
  const bitsList = [8, 10, 6, 12, 14];
  for (const bits of bitsList) {
    const enbid = Math.floor(cidNum / Math.pow(2, bits));
    const cellId = cidNum % Math.pow(2, bits);
    for (let mnc = 0; mnc <= 15; mnc++) {
      const key = mnc + '-' + enbid + '-' + cellId;
      const idx = cellLookup._E[key];
      if (idx !== undefined) {
        const r = buildCellResult(idx);
        if (r) return [r];
      }
    }
    if (cellLookup._Sm[String(enbid)]) return lookupSN(String(enbid));
  }
  return [];
}

// ── 执行查询 ──
async function doCellLookup(type: 'cgi' | 'pci' | 'sn' | 'name') {
  if (!cellLookup.dataLoaded) {
    ElMessage.warning('请先加载数据');
    return;
  }
  cellLookup.querying = true;
  cellLookup.results = [];
  cellLookup.deviceInfo = null;
  cellLookup._statCount = '查询中...';
  // 延迟以让 UI 更新
  await new Promise(r => setTimeout(r, 30));
  try {
    let res: any[] = [];
    if (type === 'cgi') res = lookupCGI(cellLookup.cgiInput);
    else if (type === 'pci') res = lookupPCI(cellLookup.pciInput, cellLookup.earfcnInput);
    else if (type === 'sn') res = lookupSN(cellLookup.snInput);
    else if (type === 'name') res = lookupName(cellLookup.nameInput);
    cellLookup.results = res;
    cellLookup._statCount = res.length > 0 ? `找到 ${res.length} 条结果` : '未找到';
  } finally {
    cellLookup.querying = false;
  }
}

// ── 自动从设备获取 ──
async function doCellAutoLookup() {
  if (!cellLookup.dataLoaded) {
    ElMessage.warning('请先加载数据');
    return;
  }
  cellLookup.querying = true;
  cellLookup.results = [];
  cellLookup.deviceInfo = null;
  cellLookup._statCount = '获取设备参数中...';
  try {
    // G5 Pro 通过 ubus (zte_nwinfo_api) 获取小区参数，与 U60 Pro 的 goform API 不同
    // 优先使用已加载的 d.value（ubus 批量请求结果），如果关键字段为空则回退到后端 API
    let info: any = null;

    const dv = d.value || {};
    if (dv.network_type) {
      // 主页面数据已加载，直接使用
      const nt = String(dv.network_type || '').toUpperCase();
      const is5G = nt.includes('NR') || nt.includes('5G') || nt.includes('SA') || nt.includes('NSA') || nt.includes('ENDC');
      info = {
        net_type: dv.network_type || '',
        operator: netWorkProvider.value || dv.network_provider || '',
        pci: String(is5G ? (dv.nr5g_pci ?? '') : (dv.lte_pci ?? '')),
        earfcn: String(is5G ? (dv.nr5g_action_channel ?? '') : (dv.lte_action_channel ?? '')),
        cell_id: String(is5G ? (dv.nr5g_cell_id ?? '') : (dv.cell_id ?? '')),
        rsrp: String(is5G ? (dv.nr5g_rsrp ?? '') : (dv.lte_rsrp ?? '')),
        is_5g: is5G,
      };
    }

    // 如果 d.value 没有数据，回退到后端 API（后端使用 ubus 获取）
    if (!info || !info.pci) {
      try {
        const res = await axios.get('/api/system/cell-lookup/device-info');
        if (res.data.code === 0 && res.data.data) {
          info = res.data.data;
        }
      } catch (e2) {
        // 后端 API 也失败，继续用空 info
      }
    }

    if (!info) info = { net_type: '', operator: '', pci: '', earfcn: '', cell_id: '', rsrp: '', is_5g: false };
    cellLookup.deviceInfo = info;
    let res2: any[] = [];
    if (info.cell_id) res2 = lookupCellID(info.cell_id);
    if (res2.length === 0 && info.pci && info.earfcn) res2 = lookupPCI(info.pci, info.earfcn);
    cellLookup.results = res2;
    cellLookup._statCount = res2.length > 0 ? `找到 ${res2.length} 条结果` : '未找到';
  } catch (e: any) {
    cellLookup._statCount = '获取失败: ' + (e?.message ?? e);
  } finally {
    cellLookup.querying = false;
  }
}

// ── 上传 ──
function beforeCellDataUpload(file: File) {
  const isGz = file.name.endsWith('.gz') || file.name.endsWith('.json');
  if (!isGz) {
    ElMessage.error('请上传 .gz 或 .json 文件');
    return false;
  }
  return true;
}

async function uploadCellDataFile(options: any) {
  const file = options.file as File;
  cellLookup.saving = true;
  cellLookup.uploadProgress = 0;
  cellLookup.uploadText = '准备上传...';
  try {
    const formData = new FormData();
    formData.append('file', file);
    const res = await axios.post('/api/system/cell-lookup/upload', formData, {
      headers: { 'Content-Type': 'multipart/form-data' },
      onUploadProgress: (e: any) => {
        if (e.total) {
          cellLookup.uploadProgress = Math.round((e.loaded / e.total) * 100);
          cellLookup.uploadText = `上传中 ${cellLookup.uploadProgress}%`;
        }
      },
    });
    if (res.data.code !== 0) throw new Error(res.data.msg);
    ElMessage.success('上传成功');
    await loadCellLookupData();
  } catch (e: any) {
    ElMessage.error('上传失败: ' + (e?.message ?? e));
  } finally {
    cellLookup.saving = false;
    cellLookup.uploadProgress = 0;
  }
}

// ── 卸载数据 ──
async function uninstallCellLookupData() {
  try {
    await ElMessageBox.confirm('确定要卸载小区数据吗？将删除数据文件。', '确认', { type: 'warning' });
  } catch { return; }
  try {
    const res = await axios.post('/api/system/cell-lookup/uninstall');
    if (res.data.code !== 0) throw new Error(res.data.msg);
    cellLookup.dataLoaded = false;
    cellLookup._S = null;
    cellLookup._C = null;
    cellLookup._P = null;
    cellLookup._Sm = null;
    cellLookup._E = null;
    cellLookup.results = [];
    cellLookup.deviceInfo = null;
    cellLookup.status = '<span style="color:#ffb74d">数据已卸载</span>';
    ElMessage.success('数据已卸载');
  } catch (e: any) {
    ElMessage.error('卸载失败: ' + (e?.message ?? e));
  }
}

function normalizeSpeedTestThreads(value: unknown) {
  const n = Number(value);
  if (!Number.isFinite(n)) return 5;
  return Math.max(1, Math.min(8, Math.round(n)));
}

function formatSpeedMbps(bytesPerSecond: number) {
  if (!Number.isFinite(bytesPerSecond) || bytesPerSecond <= 0) return '0.00 Mbps';
  return `${(bytesPerSecond * 8 / 1024 / 1024).toFixed(2)} Mbps`;
}

function formatSpeedTestBytes(bytes: number) {
  if (!Number.isFinite(bytes) || bytes <= 0) return '0 MB';
  if (bytes >= 1024 * 1024 * 1024) return `${(bytes / 1024 / 1024 / 1024).toFixed(2)} GB`;
  return `${(bytes / 1024 / 1024).toFixed(2)} MB`;
}

function resetLocalSpeedTestResult() {
  localSpeedTest.progress = 0;
  localSpeedTest.currentSpeed = '-- Mbps';
  localSpeedTest.avgSpeed = '-- Mbps';
  localSpeedTest.downloaded = '0 MB';
  localSpeedTest.elapsed = '0.00 秒';
  localSpeedTest.activeThreads = 0;
  localSpeedTest.message = '';
  speedCurve.value = [];
}

function stopLocalSpeedTest(message: unknown = '测速已停止') {
  clearSpeedSampleTimer();
  if (!localSpeedTest.running) return;
  const finalMessage = typeof message === 'string' ? message : '测速已停止';
  localSpeedTest.message = '正在停止测速...';
  localSpeedTestWorkers.forEach(worker => {
    try {
      worker.postMessage({ type: 'stop' });
    } catch {
      // ignore
    }
    worker.terminate();
  });
  localSpeedTestWorkers = [];
  localSpeedTest.running = false;
  localSpeedTest.activeThreads = 0;
  localSpeedTest.message = finalMessage;
}

// 预热时长（毫秒）：忽略 TCP 慢启动爬坡阶段，平均速度只统计进入稳态后的数据，提升准确度。
const SPEEDTEST_GRACE_MS = 800;

// 测速链接为空时回填默认链接（输入框失焦、或开始测速时触发）
function fillDefaultUrlIfEmpty() {
  if (!String(localSpeedTest.url || '').trim()) {
    localSpeedTest.url = TRAFFIC_SPEEDTEST_DEFAULT_URL;
  }
}

async function startLocalSpeedTest() {
  if (localSpeedTest.running) return;
  let testUrl = String(localSpeedTest.url || '').trim();
  if (!testUrl) testUrl = TRAFFIC_SPEEDTEST_DEFAULT_URL;   // 链接为空则回退默认链接
  if (!/^https?:\/\//i.test(testUrl)) {
    ElMessage.error('请输入 http/https 测速地址');
    return;
  }
  localSpeedTest.url = testUrl;
  localSpeedTest.threads = normalizeSpeedTestThreads(localSpeedTest.threads);
  localStorage.setItem(TRAFFIC_SPEEDTEST_URL_STORAGE_KEY, testUrl);
  localStorage.setItem(TRAFFIC_SPEEDTEST_THREADS_STORAGE_KEY, String(localSpeedTest.threads));
  localStorage.setItem(TRAFFIC_SPEEDTEST_LOOP_STORAGE_KEY, localSpeedTest.loop ? '1' : '0');
  resetLocalSpeedTestResult();
  localSpeedTest.running = true;
  localSpeedTest.message = '正在准备测速...';

  const token = localStorage.getItem('token') || '';
  const streams = localSpeedTest.threads;

  let totalBytes = 0;
  let targetBytes = 0;
  let firstByteTime = 0;       // 首字节到达时间：从这里开始计时，排除连接建立耗时
  let measureStartTime = 0;    // 预热结束、计入平均速度的起点
  let measuredBaseBytes = 0;   // measureStartTime 时刻已下载的字节数
  let finishedWorkers = 0;
  let failed = false;

  // 「当前速度」改为：固定节拍采样 + 最近 1s 滑动平均，消除原来单个 200ms 瞬时窗口
  // 在重发空窗 / 主线程抖动时砸出的「闪现极低值」。采样在定时器里做，不再被 chunk 事件驱动。
  const SAMPLE_INTERVAL_MS = 250;   // 固定采样节拍
  const SPEED_WINDOW_MS = 1000;     // 当前速度 = 最近 1s 平均
  const speedSamples: { t: number; bytes: number }[] = [];

  const sampleTick = () => {
    if (firstByteTime === 0) return;            // 还没首字节，不显示
    const now = performance.now();
    speedSamples.push({ t: now, bytes: totalBytes });
    // 丢掉窗口外的旧样本，但保留一个跨过窗口起点的样本，使窗口稳定覆盖 ~1s
    while (speedSamples.length >= 2 && speedSamples[1].t <= now - SPEED_WINDOW_MS) {
      speedSamples.shift();
    }
    const oldest = speedSamples[0];
    const dt = (now - oldest.t) / 1000;
    const bps = dt > 0 ? (totalBytes - oldest.bytes) / dt : 0;
    localSpeedTest.currentSpeed = formatSpeedMbps(bps);

    // 速度曲线：记录这一拍的 经过秒数 + 瞬时速度（Mbps）
    speedCurve.value.push({ t: (now - firstByteTime) / 1000, v: bps * 8 / 1024 / 1024 });
    if (speedCurve.value.length > SPEED_CURVE_MAX_POINTS) speedCurve.value.shift();

    // 平均速度实时更新（与最终口径一致：预热结束后累计），随时间往稳态爬升
    if (measureStartTime > 0) {
      const avgSec = (now - measureStartTime) / 1000;
      if (avgSec > 0) localSpeedTest.avgSpeed = formatSpeedMbps((totalBytes - measuredBaseBytes) / avgSec);
    }

    localSpeedTest.downloaded = formatSpeedTestBytes(totalBytes);
    localSpeedTest.elapsed = `${((now - firstByteTime) / 1000).toFixed(2)} 秒`;
    localSpeedTest.progress = targetBytes > 0 ? Math.min(100, Math.round((totalBytes / targetBytes) * 100)) : 0;
  };

  const finishSpeedTest = (message = '测速完成') => {
    if (!localSpeedTest.running) return;
    clearSpeedSampleTimer();
    const endTime = performance.now();
    let avgBytes = totalBytes;
    let avgSeconds = Math.max((endTime - (firstByteTime || endTime)) / 1000, 0.001);
    if (measureStartTime > 0 && endTime - measureStartTime >= 300) {
      avgBytes = totalBytes - measuredBaseBytes;
      avgSeconds = (endTime - measureStartTime) / 1000;
    }
    const avg = avgBytes / avgSeconds;
    localSpeedTest.currentSpeed = formatSpeedMbps(avg);
    localSpeedTest.avgSpeed = formatSpeedMbps(avg);
    localSpeedTest.downloaded = formatSpeedTestBytes(totalBytes);
    localSpeedTest.elapsed = `${((endTime - (firstByteTime || endTime)) / 1000).toFixed(2)} 秒`;
    localSpeedTest.progress = targetBytes > 0 ? 100 : localSpeedTest.progress;
    localSpeedTest.message = message;
    localSpeedTest.running = false;
    localSpeedTest.activeThreads = 0;
    localSpeedTestWorkers.forEach(worker => worker.terminate());
    localSpeedTestWorkers = [];
  };

  const handleWorkerMessage = (event: MessageEvent<any>) => {
    const data = event.data || {};
    if (data.type === 'length') {
      const bytes = Number(data.bytes);
      if (Number.isFinite(bytes) && bytes > 0) targetBytes += bytes;
      return;
    }
    if (data.type === 'progress') {
      const bytes = Number(data.bytes);
      if (!Number.isFinite(bytes) || bytes <= 0) return;
      const now = performance.now();
      if (firstByteTime === 0) {
        firstByteTime = now;
        localSpeedTest.message = localSpeedTest.loop ? '循环测速中...' : '测速中...';
      }
      totalBytes += bytes;
      if (measureStartTime === 0 && now - firstByteTime >= SPEEDTEST_GRACE_MS) {
        measureStartTime = now;
        measuredBaseBytes = totalBytes;
      }
      // 速度/进度的 UI 更新交给 sampleTick 定时器，这里只累加字节
      return;
    }
    if (data.type === 'done' || data.type === 'stopped') {
      finishedWorkers += 1;
      localSpeedTest.activeThreads = Math.max(0, streams - finishedWorkers);
      if (!localSpeedTest.loop && finishedWorkers >= streams) finishSpeedTest('测速完成');
      return;
    }
    if (data.type === 'error') {
      failed = true;
      const msg = data.message || '测速失败';
      localSpeedTest.message = msg;
      ElMessage.error(msg);
      stopLocalSpeedTest(msg);
    }
  };

  clearSpeedSampleTimer();
  localSpeedTestSampleTimer = window.setInterval(sampleTick, SAMPLE_INTERVAL_MS);
  localSpeedTest.activeThreads = streams;
  localSpeedTestWorkers = Array.from({ length: streams }, (_, idx) => {
    const worker = new Worker(new URL('../workers/trafficSpeedtest.worker.ts', import.meta.url), { type: 'module' });
    worker.onmessage = handleWorkerMessage;
    worker.onerror = (event) => {
      if (failed) return;
      failed = true;
      const msg = event.message || '测速线程异常';
      localSpeedTest.message = msg;
      ElMessage.error(msg);
      stopLocalSpeedTest(msg);
    };
    worker.postMessage({
      type: 'start',
      id: idx,
      url: testUrl,
      token,
      loop: localSpeedTest.loop,
    });
    return worker;
  });
}
// 1.网络信息
const netInfoRequest = {
  jsonrpc: '2.0',
  id: 1,
  method: 'call',
  params: [
    SESSION_ID,
    'zte_nwinfo_api',
    'nwinfo_get_netinfo',
    {},
  ]
};
// 2.LAN 状态
const lanRequest = {
  jsonrpc: '2.0',
  id: 2,
  method: 'call',
  params: [
    SESSION_ID,
    'network.interface.lan',
    'status',
    {},
  ],
}
// 3.WAN IPv4
const wanRequest = {
  jsonrpc: '2.0',
  id: 3,
  method: 'call',
  params: [
    SESSION_ID,
    'network.interface.zte_wan',
    'status',
    {},
  ],
}
// 4.WAN IPv6
const wan6Request = {
  jsonrpc: '2.0',
  id: 4,
  method: 'call',
  params: [
    SESSION_ID,
    'network.interface.zte_wan6',
    'status',
    {},
  ],
}
// 5.流量统计
const trafficRequest = {
  jsonrpc: '2.0',
  id: 5,
  method: 'call',
  params: [
    SESSION_ID,
    'zwrt_data',
    'get_wwandst',
    { source_module: 'web', cid: 1, type: 4 },
  ],
}
// 6.设备信息
const deviceInfoRequest = {
  jsonrpc: '2.0',
  id: 6,
  method: 'call',
  params: [
    SESSION_ID,
    'zwrt_mc.device.manager',
    'get_device_info',
    {},
  ],
}
// 7.CPU 温度
const cpuTempRequest = {
  jsonrpc: '2.0',
  id: 7,
  method: 'call',
  params: [
    SESSION_ID,
    'zwrt_bsp.thermal',
    'get_cpu_temp',
    {},
  ],
}
// 8.SIM 信息（uci）
const simInfoRequest = {
  jsonrpc: '2.0',
  id: 8,
  method: 'call',
  params: [
    SESSION_ID,
    'uci',
    'get',
    {
      config: 'zwrt_zte_mdm',
      section: 'device_info',
    },
  ],
}
// 9.SIM 信息 2
const simInfo2Request = {
  jsonrpc: '2.0',
  id: 9,
  method: 'call',
  params: [
    SESSION_ID,
    'zwrt_zte_mdm.api',
    'get_sim_info',
    {},
  ],
}
// 10.WWAN 接口信息
const wwanRequest = {
  jsonrpc: '2.0',
  id: 10,
  method: 'call',
  params: [
    SESSION_ID,
    'zwrt_data',
    'get_wwaniface',
    {
      source_module: 'web',
      cid: 1,
      connect_status: '',
    },
  ],
}
// 11.LAN 用户数
const lanUserListRequest = {
  jsonrpc: '2.0',
  id: 11,
  method: 'call',
  params: [
    SESSION_ID,
    'zwrt_router.api',
    'router_get_user_list_num',
    {},
  ],
}

// wifi 状态
const wifiStatusRequest = {
  jsonrpc: '2.0',
  id: 14,
  method: 'call',
  params: [
    SESSION_ID,
    'zwrt_wlan',
    'report',
    {},
  ],
}

// 系统版本信息
const sysVersionRequest = {
  jsonrpc: '2.0',
  id: 15,
  method: 'call',
  params: [
    SESSION_ID,
    'uci',
    'get',
    {
      config: 'zwrt_common_info',
      section: 'common_config',
    },
  ],
};

const usbStatusRequest = {
  jsonrpc: '2.0',
  id: 16,
  method: 'call',
  params: [
    SESSION_ID,
    'zwrt_bsp.usb',
    'list',
    {},
  ],
};

const airplaneModeRequest = {
  jsonrpc: '2.0',
  id: 17,
  method: 'call',
  params: [
    SESSION_ID,
    'uci',
    'get',
    {
      config: 'zte_nwinfo',
      section: 'sys_info',
      option: 'operate_mode',
    },
  ],
};

// 1.网络信息 => netInfoRequest
// 2.LAN 状态 => lanRequest
// 3.WAN IPv4 => wanRequest
// 4.WAN IPv6 => wan6Request
// 5.流量统计 => trafficRequest
// 6.设备信息 => deviceInfoRequest
// 7.CPU 温度 => cpuTempRequest
// 8.SIM 信息（uci） => simInfoRequest
// 9.SIM 信息 2 => simInfo2Request
// 10.WWAN 接口信息 => wwanRequest
// 11.LAN 用户数 => lanUserListRequest
const batchRequests = [
  netInfoRequest,
  lanRequest,
  wanRequest,
  wan6Request,
  trafficRequest,
  deviceInfoRequest,
  cpuTempRequest,
  simInfoRequest,
  simInfo2Request,
  wifiStatusRequest,
  sysVersionRequest,
  usbStatusRequest,
  wwanRequest,
  lanUserListRequest,
  airplaneModeRequest,
]


// 计算属性
const dataReady = computed(() => !!data.value);
const connectionStatusClass = computed(() => {
  if (connectionOk.value) return 'online';
  if (loading.value || !connectionLoaded.value) return 'pending';
  return 'offline';
});
const connectionStatusText = computed(() => {
  if (connectionOk.value) return '已连接';
  if (loading.value && !connectionLoaded.value) return '连接中';
  if (connectionLoaded.value) return '连接失败';
  return '未加载';
});

// WAN 拨号连接状态（wwanInfo.connect_status）→ 信号卡片上的 tag 文案与配色，
// 替换原先固定的“已激活”，真实反映 IPv4/IPv6 的连接情况。
const connectStatusTag = computed<{ text: string; className: string }>(() => {
  switch (wwanInfo.value.connect_status) {
    case 'ipv4_ipv6_connected': return { text: 'IPv4/IPv6', className: 'success' };
    case 'ipv4_connected':      return { text: 'IPv4',      className: 'success' };
    case 'ipv6_connected':      return { text: 'IPv6',      className: 'success' };
    case 'connecting':          return { text: '连接中',    className: 'warning' };
    case 'disconnected':        return { text: '未连接',    className: 'danger'  };
    default:                    return { text: '未知',      className: 'unknown' };
  }
});
const d = computed(() => data.value || {});

const signalBars = computed(() => {
  const bars = Number(d.value.signalbar || 0);
  if (Number.isNaN(bars)) return 0;
  return Math.max(0, Math.min(5, bars));
});

// 信号强度分级，用于给信号条整体着色（弱=红 / 中=橙 / 强=绿）
const signalLevelClass = computed(() => {
  const b = signalBars.value;
  if (b <= 0) return 'level-none';
  if (b <= 2) return 'level-weak';
  if (b === 3) return 'level-medium';
  return 'level-strong';
});

// 格式化函数
function formatDbm(v: unknown): string {
  const n = Number(v);
  if (Number.isNaN(n)) return '-';
  return `${n} dBm`;
}

function formatDb(v: unknown): string {
  const n = Number(v);
  if (Number.isNaN(n)) return '-';
  return `${n} dB`;
}

function formatSnr(v: unknown): string {
  const n = Number(v);
  if (Number.isNaN(n)) return '-';
  return `${n.toFixed(1)} dB`;
}

function formatUptime(seconds?: number): string {
  if (!seconds || seconds <= 0) return '-';

  const days = Math.floor(seconds / 86400);
  const hours = Math.floor((seconds % 86400) / 3600);
  const minutes = Math.floor((seconds % 3600) / 60);
  const secs = Math.floor(seconds % 60);

  const parts: string[] = [];
  if (days) parts.push(`${days}天`);
  parts.push(`${hours}小时`);
  parts.push(`${minutes}分`);
  // if (secs || parts.length === 0) parts.push(`${secs}秒`);
  return parts.join('');
}

function formatSpeed(bytesPerSecond: number): string {
  if (!bytesPerSecond) return '0 B/s';
  const units = ['B/s', 'KB/s', 'MB/s', 'GB/s'];
  let size = bytesPerSecond;
  let unitIndex = 0;

  while (size >= 1024 && unitIndex < units.length - 1) {
    size /= 1024;
    unitIndex++;
  }

  return `${size.toFixed(unitIndex === 0 ? 0 : 1)} ${units[unitIndex]}`;
}

function formatBytes(bytes: number): string {
  if (!bytes) return '-';
  const units = ['B', 'KB', 'MB', 'GB', 'TB'];
  let size = bytes;
  let unitIndex = 0;

  while (size >= 1024 && unitIndex < units.length - 1) {
    size /= 1024;
    unitIndex++;
  }

  return `${size.toFixed(unitIndex === 0 ? 0 : 1)} ${units[unitIndex]}`;
}

function formatNumber(num: number): string {
  if (!num) return '-';
  return num.toLocaleString();
}

// 系统信息格式化函数
function formatLoad(load: number): string {
  return (load / 1000).toFixed(2);
}

function formatMemory(KB: number): string {
  if (!KB) return '-';
  const units = ['B', 'KB', 'MB', 'GB'];
  let size = KB * 1024;
  let unitIndex = 0;

  while (size >= 1024 && unitIndex < units.length - 1) {
    size /= 1024;
    unitIndex++;
  }

  return `${size.toFixed(unitIndex === 0 ? 0 : 1)} ${units[unitIndex]}`;
}

function formatMemoryPercent(used: number, total: number): number {
  if (!total) return 0;
  return Math.round((used / total) * 100);
}

function formatCpuTemp(temp: number): string {
  if (!temp) return '-';
  return `${temp}°C`;
}

// 信号强度百分比计算函数
function getRssiPercent(rssi: number): number {
  if (!rssi) return 0;
  // RSSI: -120dBm (0%) 到 -30dBm (100%)
  const min = -120;
  const max = -30;
  const percent = Math.max(
    0,
    Math.min(100, ((rssi - min) / (max - min)) * 100)
  );
  return Math.round(percent);
}

function getRsrpPercent(rsrp: number): number {
  if (!rsrp) return 0;
  // RSRP: -140dBm (0%) 到 -70dBm (100%)
  const min = -140;
  const max = -70;
  const percent = Math.max(
    0,
    Math.min(100, ((rsrp - min) / (max - min)) * 100)
  );
  return Math.round(percent);
}

function getRsrqPercent(rsrq: number): number {
  if (!rsrq) return 0;
  // RSRQ: -20dB (0%) 到 -3dB (100%)
  const min = -20;
  const max = -3;
  const percent = Math.max(
    0,
    Math.min(100, ((rsrq - min) / (max - min)) * 100)
  );
  return Math.round(percent);
}

function getSnrPercent(snr: number): number {
  if (!snr) return 0;
  // SNR: 0dB (0%) 到 30dB (100%)
  const min = 0;
  const max = 30;
  const percent = Math.max(0, Math.min(100, ((snr - min) / (max - min)) * 100));
  return Math.round(percent);
}

type SignalMetric = 'rsrp' | 'rsrq' | 'sinr' | 'rssi';
type SignalGrade = 'excellent' | 'good' | 'fair' | 'poor' | 'unknown';
type SignalType = 'nr' | 'lte';
type SignalHelpKey = `${SignalType}-${SignalMetric}`;

interface SignalStatus {
  text: string;
  className: SignalGrade;
  score: number;
}

interface SignalHelpRange {
  label: string;
  className: SignalGrade;
}

interface SignalHelp {
  title: string;
  description: string;
  ranges: SignalHelpRange[];
}

const signalStatusMap: Record<SignalGrade, SignalStatus> = {
  excellent: { text: '优秀', className: 'excellent', score: 4 },
  good: { text: '良好', className: 'good', score: 3 },
  fair: { text: '一般', className: 'fair', score: 2 },
  poor: { text: '较差', className: 'poor', score: 1 },
  unknown: { text: '未知', className: 'unknown', score: 0 },
};

const signalHelpMap: Record<SignalMetric, SignalHelp> = {
  rsrp: {
    title: 'RSRP：信号覆盖强度',
    description: '主要看基站信号到设备这里有多强。数值是负数，越接近 0 越好。',
    ranges: [
      { label: '≥ -85 dBm：优秀', className: 'excellent' },
      { label: '-95 到 -86 dBm：良好', className: 'good' },
      { label: '-105 到 -96 dBm：一般', className: 'fair' },
      { label: '< -105 dBm：较差', className: 'poor' },
    ],
  },
  rsrq: {
    title: 'RSRQ：信号质量',
    description: '主要看信号是否干净、是否拥挤。数值也是负数，越接近 0 越好。',
    ranges: [
      { label: '≥ -8 dB：优秀', className: 'excellent' },
      { label: '-11 到 -9 dB：良好', className: 'good' },
      { label: '-15 到 -12 dB：一般', className: 'fair' },
      { label: '< -15 dB：较差', className: 'poor' },
    ],
  },
  sinr: {
    title: 'SINR：信噪比',
    description: '主要看有用信号比干扰和噪声强多少。数值越大越好。',
    ranges: [
      { label: '≥ 20 dB：优秀', className: 'excellent' },
      { label: '13 到 19.9 dB：良好', className: 'good' },
      { label: '> 0 到 12.9 dB：一般', className: 'fair' },
      { label: '≤ 0 dB：较差', className: 'poor' },
    ],
  },
  rssi: {
    title: 'RSSI：接收总强度',
    description: '包含有用信号、干扰和噪声，只适合作辅助参考。数值越接近 0 越好。',
    ranges: [
      { label: '≥ -65 dBm：优秀', className: 'excellent' },
      { label: '-75 到 -66 dBm：良好', className: 'good' },
      { label: '-85 到 -76 dBm：一般', className: 'fair' },
      { label: '< -85 dBm：较差', className: 'poor' },
    ],
  },
};

const openedSignalHelp = ref<SignalHelpKey | null>(null);

function getSignalHelpKey(type: SignalType, metric: SignalMetric): SignalHelpKey {
  return `${type}-${metric}`;
}

function isSignalHelpOpen(type: SignalType, metric: SignalMetric): boolean {
  return openedSignalHelp.value === getSignalHelpKey(type, metric);
}

function toggleSignalHelp(type: SignalType, metric: SignalMetric) {
  const key = getSignalHelpKey(type, metric);
  openedSignalHelp.value = openedSignalHelp.value === key ? null : key;
}

async function netSelectChange(value: string) {
  networkForm.net_select = value;
  await applyNetworkMode();
}

async function openNetworkSettingsDialog() {
  await fetchAllData();
  syncNetworkFormFromCurrent();
  networkSettingsDialogVisible.value = true;
  loadAirplaneMode();
}

function openWifiSettingsDialog() {
  syncWifiFormFromCurrent();
  wifiSettingsDialogVisible.value = true;
  loadWifiSettings();
  loadThermalPolicy();
}

function syncNetworkFormFromCurrent() {
  networkForm.net_select = d.value?.net_select || '';
  networkForm.lte_bands = parseBandList(d.value?.lte_band, lteBandOptions);
  networkForm.nr_bands = parseBandList(currentNRBandLockValue(), nrBandOptions);
  syncLTECellLockFromCurrent();
  syncNRCellLockFromCurrent();
}

function syncWifiFormFromCurrent() {
  wifiForm.high_performance = !!wifiInfo.value.highPerformance;
  wifiForm.wifi24_enabled = !!wifiInfo.value.wifiStatus24;
  wifiForm.wifi5_enabled = !!wifiInfo.value.wifiStatus5;
}

// ── 温控策略 ──
async function loadThermalPolicy() {
  thermalLoading.value = true;
  try {
    const resultMap = await callUbusBatch([
      { jsonrpc: '2.0', id: 1, method: 'call', params: [SESSION_ID, 'zwrt_bsp.thermal', 'get_policy', {}] },
    ]);
    const currentPolicy = resultMap[1]?.current_policy;
    // current_policy: 1 = 温控开启（默认），0 = 温控关闭
    wifiForm.thermal_disabled = (currentPolicy === 0);
  } catch (e) {
    console.error('[loadThermalPolicy] failed:', e);
  } finally {
    thermalLoading.value = false;
  }
}

async function applyThermalSetting() {
  wifiSettingsSaving.value = 'thermal';
  try {
    const action = wifiForm.thermal_disabled ? 0 : 1;
    const resultMap = await callUbusBatch([
      { jsonrpc: '2.0', id: 1, method: 'call', params: [SESSION_ID, 'zwrt_bsp.thermal', 'set_policy', { name: 19, action: action }] },
    ]);
    // 检查 ubus 是否返回了错误
    if (!resultMap[1]) {
      ElMessage.error('温控设置失败：ubus 无响应');
      return;
    }
    // 设置后重新读取确认
    const confirmMap = await callUbusBatch([
      { jsonrpc: '2.0', id: 1, method: 'call', params: [SESSION_ID, 'zwrt_bsp.thermal', 'get_policy', {}] },
    ]);
    const actual = confirmMap[1]?.current_policy;
    if (actual !== action) {
      ElMessage.warning(`温控设置可能未生效（当前值: ${actual}，期望: ${action}）`);
    } else {
      ElMessage.success(wifiForm.thermal_disabled ? '已关闭温控（重启后自动恢复）' : '已开启温控');
    }
  } catch (e: any) {
    console.error('[applyThermalSetting] failed:', e);
    ElMessage.error(e.message || '温控设置失败');
  } finally {
    wifiSettingsSaving.value = '';
  }
}

async function applyNetworkMode() {
  if (!networkForm.net_select) return;
  networkApplying.value = 'mode';
  try {
    const res = await axios.post('/api/network/mode', { net_select: networkForm.net_select });
    if (res.data.code !== 0) throw new Error(res.data.msg || '模式切换失败');
    ElMessage.success('模式切换成功');
    setTimeout(fetchAllData, 3000);
  } catch (err: any) {
    console.error('模式切换失败', err);
    ElMessage.error(err.message || '模式切换失败');
  } finally {
    networkApplying.value = '';
  }
}

function applyAirplaneModeValue(value: unknown) {
  const mode = String(value || '').toUpperCase();
  airplaneMode.enabled = mode === 'OFFLINE' || mode === 'LOW_POWER' || mode === '0';
  airplaneMode.status = mode ? `operate_mode=${mode}` : '';
}

async function loadAirplaneMode() {
  airplaneMode.loading = true;
  try {
    const resultMap = await callUbusBatch([{
      jsonrpc: '2.0',
      id: 1,
      method: 'call',
      params: [SESSION_ID, 'uci', 'get', {
        config: 'zte_nwinfo',
        section: 'sys_info',
        option: 'operate_mode',
      }],
    }]);
    applyAirplaneModeValue(resultMap[1]?.value);
  } catch (err: any) {
    airplaneMode.status = '读取飞行模式状态失败: ' + (err?.message ?? err);
  } finally {
    airplaneMode.loading = false;
  }
}

async function setAirplaneMode(enabled: boolean) {
  const previous = airplaneMode.enabled;
  airplaneMode.enabled = enabled;
  networkApplying.value = 'airplane';
  airplaneMode.status = enabled ? '正在开启飞行模式...' : '正在关闭飞行模式...';
  try {
    await callUbusBatch([{
      jsonrpc: '2.0',
      id: 1,
      method: 'call',
      params: [SESSION_ID, 'zte_nwinfo_api', 'nwinfo_set_mode', {
        operate_mode: enabled ? '0' : '1',
      }],
    }]);
    applyAirplaneModeValue(enabled ? 'OFFLINE' : 'ONLINE');
    ElMessage.success(enabled ? '飞行模式已开启' : '飞行模式已关闭');
    setTimeout(fetchAllData, enabled ? 1000 : 3000);
  } catch (err: any) {
    airplaneMode.enabled = previous;
    airplaneMode.status = err.message || '飞行模式切换失败';
    ElMessage.error(airplaneMode.status);
  } finally {
    networkApplying.value = '';
  }
}

function parseBandsFromCarrierString(raw: unknown, bandIndex: number): number[] {
  if (!raw || typeof raw !== 'string') return [];
  const bands = raw
    .split(';')
    .map(item => Number(item.split(',')[bandIndex]))
    .filter(band => Number.isFinite(band));
  return [...new Set(bands)];
}

function parseBandList(raw: unknown, allowed: number[]): number[] {
  if (!raw || typeof raw !== 'string') return [];
  return [...new Set(raw
    .split(',')
    .map(item => Number(String(item).trim().replace(/^[bn]/i, '')))
    .filter(band => Number.isFinite(band) && allowed.includes(band)))];
}

function currentNRBandLockValue(): unknown {
  const type = String(d.value?.network_type || '').toUpperCase();
  if (type === 'NSA') return d.value?.nr5g_nsa_band_lock;
  return d.value?.nr5g_sa_band_lock || d.value?.nr5g_nsa_band_lock;
}

function getCurrentLTEBands(): number[] {
  return parseBandsFromCarrierString(d.value?.lteca, 1)
    .filter(band => lteBandOptions.includes(band));
}

function getCurrentNRBands(): number[] {
  const bands = parseBandsFromCarrierString(d.value?.nrca, 3);
  const primary = Number(String(d.value?.nr5g_action_band || '').replace(/^n/i, ''));
  if (Number.isFinite(primary)) bands.unshift(primary);
  return [...new Set(bands)].filter(band => nrBandOptions.includes(band));
}

function lockCurrentLTEBands() {
  const bands = getCurrentLTEBands();
  if (!bands.length) {
    ElMessage.warning('未读取到当前 4G 频段');
    return;
  }
  networkForm.lte_bands = bands;
}

function selectAllLTEBands() {
  networkForm.lte_bands = [...lteBandOptions];
}

function lockCurrentNRBands() {
  const bands = getCurrentNRBands();
  if (!bands.length) {
    ElMessage.warning('未读取到当前 5G 频段');
    return;
  }
  networkForm.nr_bands = bands;
}

function selectAllNRBands() {
  networkForm.nr_bands = [...nrBandOptions];
}

async function applyLTEBandLock() {
  networkApplying.value = 'lteBand';
  try {
    const res = await axios.post('/api/network/band/lte', { bands: networkForm.lte_bands });
    if (res.data.code !== 0) throw new Error(res.data.msg || '4G 锁频失败');
    ElMessage.success(networkForm.lte_bands.length === lteBandOptions.length ? '4G 已切换为自动频段' : '4G 锁频已应用');
    fetchAllData();
  } catch (err: any) {
    ElMessage.error(err.message || '4G 锁频失败');
  } finally {
    networkApplying.value = '';
  }
}

async function applyNRBandLock() {
  networkApplying.value = 'nrBand';
  try {
    const res = await axios.post('/api/network/band/nr', { bands: networkForm.nr_bands });
    if (res.data.code !== 0) throw new Error(res.data.msg || '5G 锁频失败');
    ElMessage.success(networkForm.nr_bands.length === nrBandOptions.length ? '5G 已切换为自动频段' : '5G 锁频已应用');
    fetchAllData();
  } catch (err: any) {
    ElMessage.error(err.message || '5G 锁频失败');
  } finally {
    networkApplying.value = '';
  }
}

function fillCurrentLTECell(showMessage = true) {
  networkForm.lock_lte_pci = String(d.value?.lte_pci || formatNrca(d.value?.lteca, '', 0, 0) || '').replace('-', '');
  networkForm.lock_lte_earfcn = String(d.value?.lte_action_channel || formatNrca(d.value?.lteca, '', 0, 3) || '').replace('-', '');
  if (showMessage) ElMessage.success('已填入当前 4G 小区');
}

function syncLTECellLockFromCurrent() {
  const values = parseCellLockValue(d.value?.lock_lte_cell);
  networkForm.lock_lte_pci = values[0] || '';
  networkForm.lock_lte_earfcn = values[1] || '';
}

function fillCurrentNRCell(showMessage = true) {
  networkForm.lock_nr_pci = String(d.value?.nr5g_pci || formatNrca(d.value?.nrca, '', 0, 1) || '').replace('-', '');
  networkForm.lock_nr_earfcn = String(d.value?.nr5g_action_channel || formatNrca(d.value?.nrca, '', 0, 4) || '').replace('-', '');
  networkForm.lock_nr_band = String(d.value?.nr5g_action_band || formatNrca(d.value?.nrca, '', 0, 3) || '').replace(/^n/i, '').replace('-', '');
  if (showMessage) ElMessage.success('已填入当前 5G 小区');
}

function syncNRCellLockFromCurrent() {
  const values = parseCellLockValue(d.value?.lock_nr_cell);
  networkForm.lock_nr_pci = values[0] || '';
  networkForm.lock_nr_earfcn = values[1] || '';
  networkForm.lock_nr_band = values[2] || '';
}

function parseCellLockValue(raw: unknown): string[] {
  if (!raw || typeof raw !== 'string') return [];
  return raw.match(/\d+/g) || [];
}

function clearLTECell() {
  networkForm.lock_lte_pci = '0';
  networkForm.lock_lte_earfcn = '0';
}

function clearNRCell() {
  networkForm.lock_nr_pci = '0';
  networkForm.lock_nr_earfcn = '0';
  networkForm.lock_nr_band = '0';
}

async function applyLTECellLock() {
  networkApplying.value = 'lteCell';
  try {
    const res = await axios.post('/api/network/cell/lte', {
      pci: networkForm.lock_lte_pci,
      earfcn: networkForm.lock_lte_earfcn,
    });
    if (res.data.code !== 0) throw new Error(res.data.msg || '4G 小区锁定失败');
    ElMessage.success(networkForm.lock_lte_pci === '0' ? '4G 小区已解锁' : '4G 小区已锁定');
    fetchAllData();
  } catch (err: any) {
    ElMessage.error(err.message || '4G 小区锁定失败');
  } finally {
    networkApplying.value = '';
  }
}

async function applyNRCellLock() {
  networkApplying.value = 'nrCell';
  try {
    const res = await axios.post('/api/network/cell/nr', {
      pci: networkForm.lock_nr_pci,
      earfcn: networkForm.lock_nr_earfcn,
      band: networkForm.lock_nr_band,
    });
    if (res.data.code !== 0) throw new Error(res.data.msg || '5G 小区锁定失败');
    ElMessage.success(networkForm.lock_nr_pci === '0' ? '5G 小区已解锁' : '5G 小区已锁定');
    fetchAllData();
  } catch (err: any) {
    ElMessage.error(err.message || '5G 小区锁定失败');
  } finally {
    networkApplying.value = '';
  }
}

function valuesFromUci(payload: any): Record<string, any> {
  return payload?.values || payload?.data?.values || payload || {};
}

async function loadWifiSettings() {
  try {
    const res = await axios.get('/api/wifi/settings');
    if (res.data.code !== 0) return;
    const wifi0 = valuesFromUci(res.data.data?.wifi0);
    const wifi1 = valuesFromUci(res.data.data?.wifi1);
    wifiForm.txpower = normalizeWifiTxPower(wifi0.txpowerpercent || wifi1.txpowerpercent || wifiForm.txpower || 100);
    wifiForm.country = wifi0.country || wifi1.country || wifiForm.country;
  } catch {
    // G5 Pro 外的开发环境可能没有 ubus，这里保持静默。
  }

  // 读取 MLO / Band Steering / 波束成形状态（直接从已轮询的 wifiStatus 获取）
  if (wifiStatus.value?.mlo_enable !== undefined) {
    wifiForm.mlo = wifiStatus.value.mlo_enable === '1'
  }
  if (wifiStatus.value?.lbd_enable !== undefined) {
    wifiForm.lbd = wifiStatus.value.lbd_enable === '1'
  }
  if (wifiStatus.value?.beamforming !== undefined) {
    wifiForm.beamforming = wifiStatus.value.beamforming === '1'
  } else if (wifiStatus.value?.wifi_beamform_enable !== undefined) {
    wifiForm.beamforming = wifiStatus.value.wifi_beamform_enable === '1'
  }
}

async function applyWifiPerformance() {
  await psmSetHandler(wifiForm.high_performance, false);
}

function wifiAttrs(txpower: number, country: string) {
  const attrs: Record<string, string> = {};
  if (txpower) attrs.txpowerpercent = String(txpower);
  if (country) attrs.country = country;
  return attrs;
}

async function applyWifiSettings() {
  wifiSettingsSaving.value = 'settings';
  try {
    const res = await axios.post('/api/wifi/settings', {
      wifi0: wifiAttrs(wifiForm.txpower, wifiForm.country),
      wifi1: wifiAttrs(wifiForm.txpower, wifiForm.country),
    });
    if (res.data.code !== 0) throw new Error(res.data.msg || 'WiFi 参数应用失败');
    ElMessage.success('WiFi 参数已应用');
    loadWifiSettings();
  } catch (err: any) {
    ElMessage.error(err.message || 'WiFi 参数应用失败');
  } finally {
    wifiSettingsSaving.value = '';
  }
}

async function setWifiPerformance(highPerformance: boolean) {
  const res = await axios.post('/api/wifi/psm/set', {
    ifaces: ['ra0', 'rai0', 'rai1'],
    mode: highPerformance ? 'off' : 'on',
  });
  if (res.data.code !== 0) throw new Error(res.data.msg || 'WiFi 性能模式应用失败');
}

async function setWifiRadioState(iface: string, up: boolean) {
  const res = await axios.post('/api/wifi/state/set', {
    ifaces: [iface],
    up,
  });
  if (res.data.code !== 0) throw new Error(res.data.msg || 'WiFi 开关应用失败');
}

async function setWifiUciSettings() {
  const res = await axios.post('/api/wifi/settings', {
    wifi0: wifiAttrs(wifiForm.txpower, wifiForm.country),
    wifi1: wifiAttrs(wifiForm.txpower, wifiForm.country),
  });
  if (res.data.code !== 0) throw new Error(res.data.msg || 'WiFi 参数应用失败');
}

async function setWifiTxPowerSettings() {
  const res = await axios.post('/api/wifi/settings', {
    wifi0: wifiAttrs(wifiForm.txpower, ''),
    wifi1: wifiAttrs(wifiForm.txpower, ''),
  });
  if (res.data.code !== 0) throw new Error(res.data.msg || '发射功率应用失败');
}

async function setWifiCountrySettings() {
  const country = String(wifiForm.country || '').trim().toUpperCase();
  if (!/^[A-Za-z]{2}$/.test(country)) throw new Error('国家码必须是 2 位字母');
  wifiForm.country = country;
  const res = await axios.post('/api/wifi/settings', {
    wifi0: wifiAttrs(0, country),
    wifi1: wifiAttrs(0, country),
  });
  if (res.data.code !== 0) throw new Error(res.data.msg || '国家码应用失败');
}

async function applyWifi24State() {
  wifiSettingsSaving.value = 'radio24';
  try {
    await setWifiRadioState('ra0', wifiForm.wifi24_enabled);
    await persistDeviceSettings();
    setTimeout(psmGetHandler, 2500);
    ElMessage.success('2.4G WiFi 设置已立即生效');
  } catch (err: any) {
    ElMessage.error(err.message || '2.4G WiFi 设置应用失败');
  } finally {
    wifiSettingsSaving.value = '';
  }
}

async function applyWifi5State() {
  wifiSettingsSaving.value = 'radio5';
  try {
    await setWifiRadioState('rai0', wifiForm.wifi5_enabled);
    await persistDeviceSettings();
    setTimeout(psmGetHandler, 2500);
    ElMessage.success('5G WiFi 设置已立即生效');
  } catch (err: any) {
    ElMessage.error(err.message || '5G WiFi 设置应用失败');
  } finally {
    wifiSettingsSaving.value = '';
  }
}

async function applyWifiPerformanceSetting() {
  wifiSettingsSaving.value = 'psm';
  try {
    await setWifiPerformance(wifiForm.high_performance);
    await persistDeviceSettings();
    psmGetHandler();
    ElMessage.success('WiFi 性能模式已应用');
  } catch (err: any) {
    ElMessage.error(err.message || 'WiFi 性能模式应用失败');
  } finally {
    wifiSettingsSaving.value = '';
  }
}

async function applyWifiTxPowerSetting() {
  wifiSettingsSaving.value = 'txpower';
  try {
    await setWifiTxPowerSettings();
    await persistDeviceSettings();
    loadWifiSettings();
    ElMessage.success('WiFi 发射功率已应用');
  } catch (err: any) {
    ElMessage.error(err.message || 'WiFi 发射功率应用失败');
  } finally {
    wifiSettingsSaving.value = '';
  }
}

async function applyWifiCountrySetting() {
  wifiSettingsSaving.value = 'country';
  try {
    await setWifiCountrySettings();
    wifiForm.wifi24_enabled = true;
    wifiForm.wifi5_enabled = true;
    await persistDeviceSettings();
    setTimeout(() => {
      psmGetHandler();
      loadWifiSettings();
    }, 3000);
    ElMessage.success('国家码已应用，2.4G 和 5G 会自动开启');
  } catch (err: any) {
    ElMessage.error(err.message || '国家码应用失败');
  } finally {
    wifiSettingsSaving.value = '';
  }
}

async function applyWifiMloSetting() {
  wifiSettingsSaving.value = 'mlo'
  try {
    const r = await execLocalCmd(
      `ubus call zwrt_wlan set '{"zte_mbb":{"mlo":"${wifiForm.mlo ? '1' : '0'}"}}' 2>&1`,
      10
    )
    if ((r.data || '').includes('"result":0') || (r.data || '').includes('"result": 0')) {
      ElMessage.success(wifiForm.mlo ? 'MLO 已开启' : 'MLO 已关闭')
    } else {
      ElMessage.error('MLO 设置失败: ' + (r.data || '').trim())
    }
  } catch (e: any) {
    ElMessage.error('MLO 设置失败: ' + (e.message || e))
  } finally {
    wifiSettingsSaving.value = ''
  }
}

async function applyWifiLbdSetting() {
  wifiSettingsSaving.value = 'lbd'
  try {
    const r = await execLocalCmd(
      `ubus call zwrt_wlan set '{"zte_mbb":{"lbd":"${wifiForm.lbd ? '1' : '0'}"}}' 2>&1`,
      10
    )
    if ((r.data || '').includes('"result":0') || (r.data || '').includes('"result": 0')) {
      ElMessage.success(wifiForm.lbd ? 'Band Steering 已开启' : 'Band Steering 已关闭')
    } else {
      ElMessage.error('Band Steering 设置失败: ' + (r.data || '').trim())
    }
  } catch (e: any) {
    ElMessage.error('Band Steering 设置失败: ' + (e.message || e))
  } finally {
    wifiSettingsSaving.value = ''
  }
}

async function applyWifiBeamformingSetting() {
  wifiSettingsSaving.value = 'beamforming'
  try {
    const r = await execLocalCmd(
      `ubus call zwrt_wlan set '{"zte_mbb":{"beamforming":"${wifiForm.beamforming ? '1' : '0'}"}}' 2>&1`,
      10
    )
    if ((r.data || '').includes('"result":0') || (r.data || '').includes('"result": 0')) {
      ElMessage.success(wifiForm.beamforming ? '波束成形已开启' : '波束成形已关闭')
    } else {
      ElMessage.error('波束成形设置失败: ' + (r.data || '').trim())
    }
  } catch (e: any) {
    ElMessage.error('波束成形设置失败: ' + (e.message || e))
  } finally {
    wifiSettingsSaving.value = ''
  }
}

async function persistDeviceSettings() {
  const res = await axios.put('/api/device/settings', buildDeviceSettings());
  if (res.data.code !== 0) throw new Error(res.data.msg || '保存用户设置失败');
}

async function saveAndApplyWifiSettings() {
  wifiSettingsSaving.value = 'all';
  try {
    await setWifiPerformance(wifiForm.high_performance);
    await setWifiRadioState('ra0', wifiForm.wifi24_enabled);
    await setWifiRadioState('rai0', wifiForm.wifi5_enabled);
    await setWifiUciSettings();
    await persistDeviceSettings();
    psmGetHandler();
    loadWifiSettings();
    ElMessage.success('WiFi 设置已保存并应用');
  } catch (err: any) {
    ElMessage.error(err.message || 'WiFi 设置应用失败');
  } finally {
    wifiSettingsSaving.value = '';
  }
}

function buildDeviceSettings(): DeviceSettings {
  return {
    wifi24_enabled: wifiForm.wifi24_enabled,
    wifi5_enabled: wifiForm.wifi5_enabled,
    wifi_txpower: String(wifiForm.txpower),
    wifi24_txpower: String(wifiForm.txpower),
    wifi5_txpower: String(wifiForm.txpower),
    wifi_country: wifiForm.country,
    wifi24_country: wifiForm.country,
    wifi5_country: wifiForm.country,
    wifi_performance: wifiForm.high_performance ? 'high' : 'power_save',
  };
}

async function loadDeviceSettings() {
  try {
    const res = await axios.get('/api/device/settings');
    if (res.data.code !== 0 || !res.data.data) return;
    const saved = res.data.data as Partial<DeviceSettings>;
    wifiForm.wifi24_enabled = saved.wifi24_enabled ?? wifiForm.wifi24_enabled;
    wifiForm.wifi5_enabled = saved.wifi5_enabled ?? wifiForm.wifi5_enabled;
    wifiForm.txpower = normalizeWifiTxPower(saved.wifi_txpower || saved.wifi24_txpower || saved.wifi5_txpower || wifiForm.txpower || 100);
    wifiForm.country = saved.wifi_country || saved.wifi24_country || saved.wifi5_country || '';
    wifiForm.high_performance = saved.wifi_performance === 'high';
  } catch {
    // ignore
  }
}

function getSignalStatus(metric: SignalMetric, rawValue: unknown): SignalStatus {
  if (rawValue === null || rawValue === undefined || rawValue === '') {
    return signalStatusMap.unknown;
  }
  const value = Number(rawValue);
  if (!Number.isFinite(value)) return signalStatusMap.unknown;

  if (metric === 'rsrp') {
    if (value === 0) return signalStatusMap.unknown;
    if (value >= -85) return signalStatusMap.excellent;
    if (value >= -95) return signalStatusMap.good;
    if (value >= -105) return signalStatusMap.fair;
    return signalStatusMap.poor;
  }

  if (metric === 'rsrq') {
    if (value === 0) return signalStatusMap.unknown;
    if (value >= -8) return signalStatusMap.excellent;
    if (value >= -11) return signalStatusMap.good;
    if (value >= -15) return signalStatusMap.fair;
    return signalStatusMap.poor;
  }

  if (metric === 'sinr') {
    if (value >= 20) return signalStatusMap.excellent;
    if (value >= 13) return signalStatusMap.good;
    if (value > 0) return signalStatusMap.fair;
    return signalStatusMap.poor;
  }

  if (value === 0) return signalStatusMap.unknown;
  if (value >= -65) return signalStatusMap.excellent;
  if (value >= -75) return signalStatusMap.good;
  if (value >= -85) return signalStatusMap.fair;
  return signalStatusMap.poor;
}

function hasUsableSignalValue(rawValue: unknown): boolean {
  if (rawValue === null || rawValue === undefined || rawValue === '') {
    return false;
  }
  const value = Number(rawValue);
  return Number.isFinite(value) && value !== 0;
}

function isSignalActive(type: 'nr' | 'lte'): boolean {
  if (type === 'nr') {
    return networkType.value === '5G' && hasUsableSignalValue(d.value.nr5g_rsrp);
  }
  return networkType.value === '4G' && hasUsableSignalValue(d.value.lte_rsrp);
}

function getSignalDisplayStatus(
  type: 'nr' | 'lte',
  metric: SignalMetric,
  rawValue: unknown
): SignalStatus {
  if (!isSignalActive(type)) return signalStatusMap.unknown;
  return getSignalStatus(metric, rawValue);
}

function getSignalValueClass(metric: SignalMetric, rawValue: unknown): string {
  return `signal-value ${getSignalStatus(metric, rawValue).className}`;
}

function getAverageSignalStatus(statuses: SignalStatus[]): SignalStatus {
  const validStatuses = statuses.filter(item => item.className !== 'unknown');
  if (!validStatuses.length) return signalStatusMap.unknown;

  const averageScore =
    validStatuses.reduce((total, item) => total + item.score, 0) /
    validStatuses.length;

  let status: SignalStatus;
  if (averageScore >= 3.5) {
    status = signalStatusMap.excellent;
  } else if (averageScore >= 2.5) {
    status = signalStatusMap.good;
  } else if (averageScore >= 1.5) {
    status = signalStatusMap.fair;
  } else {
    status = signalStatusMap.poor;
  }

  const weakestScore = Math.min(...validStatuses.map(item => item.score));
  if (weakestScore <= 1 && status.score > signalStatusMap.fair.score) {
    return signalStatusMap.fair;
  }
  if (weakestScore <= 2 && status.score > signalStatusMap.good.score) {
    return signalStatusMap.good;
  }
  return status;
}

function getNetworkSignalStatus(type: 'nr' | 'lte'): SignalStatus {
  if (!isSignalActive(type)) return signalStatusMap.unknown;

  if (type === 'nr') {
    return getAverageSignalStatus([
      getSignalStatus('rsrp', d.value.nr5g_rsrp),
      getSignalStatus('rsrq', d.value.nr5g_rsrq),
      getSignalStatus('sinr', d.value.nr5g_snr),
      getSignalStatus('rssi', d.value.nr5g_rssi),
    ]);
  }

  return getAverageSignalStatus([
    getSignalStatus('rsrp', d.value.lte_rsrp),
    getSignalStatus('rsrq', d.value.lte_rsrq),
    getSignalStatus('sinr', d.value.lte_snr),
    getSignalStatus('rssi', d.value.lte_rssi),
  ]);
}

// 获取载波信息
function formatNrca(nrca: string, pre: string, type: number, index: number): string {
  if (!nrca) return '-';
  const carriers = nrca.split(';').filter(item => item.trim() !== '');
  const carrier = carriers[type];
  if (!carrier) return '-';
  const fields = carrier.split(',');
  // index 越界
  if (index < 0 || index >= fields.length) return '-';
  const value = fields[index];
  // 参数为空
  if (!value || value.trim() === '') return '-';
  const num = Number(value);
  if (Number.isNaN(num)) return '-';
  return pre + String(num);
}

// 获取网络运营商
const netWorkProvider = computed(() => {
  let provider = data.value?.network_provider;
  const fullname = data.value?.network_provider_fullname;
  const Operator = simInfo2?.value?.Operator;

  if (!provider && !fullname) return '-';
  // 中国联通 特殊处理
  if (provider === 'UNICOM') provider = 'CUCC';
  const providerMap: Record<string, string> = {
    CMCC: '中国移动',
    CUCC: '中国联通',
    UNICOM: '中国联通',
    CT: '中国电信',
    CBN: '中国广电',
  };
  // 优先走 code 映射，映射不到再走后端全名
  return providerMap[provider] ?? fullname ?? '-';
});

async function callUbusBatch(
    requests: any[]
): Promise<Record<number, any>> {
  const resp = await axios.post<ZteRpcResponse[]>(
      '/api/ubus', requests
  )
  const map: Record<number, any> = {}
  for (const item of resp.data) {
    const [code, data] = item.result
    if (code === 0) {
      map[item.id] = data
    } else {
      console.error(`ubus call failed, id=${item.id}`, data)
    }
  }
  return map
}

let fetchPromise: Promise<void> | null = null
async function fetchAllData() {
  if (fetchPromise) return fetchPromise
  fetchPromise = doFetchAllData().finally(() => { fetchPromise = null })
  return fetchPromise
}

async function doFetchAllData() {
  loading.value = true
  error.value = null
  try {
    const resultMap = await callUbusBatch(batchRequests)
    if (!resultMap[1]) {
      throw new Error('关键状态数据缺失')
    }
    // 按 id 取值（清晰又稳定）
    data.value        = resultMap[1]
    if (!networkForm.net_select && resultMap[1]?.net_select) {
      networkForm.net_select = resultMap[1].net_select
    }
    lanData.value     = resultMap[2]
    wanData.value     = resultMap[3]
    wan6Data.value    = resultMap[4]
    trafficData.value = resultMap[5]
    deviceInfo.value  = resultMap[6]
    cpuTemp.value     = resultMap[7]
    // 记录 CPU 温度历史
    if (typeof cpuTemp.value?.cpuss_temp === 'number') {
      const now = Date.now() / 1000;
      cpuTempCurve.value.push({ t: now, v: cpuTemp.value.cpuss_temp });
      if (cpuTempCurve.value.length > TEMP_CURVE_MAX_POINTS) {
        cpuTempCurve.value = cpuTempCurve.value.slice(-TEMP_CURVE_MAX_POINTS);
      }
    }
    simInfo.value     = resultMap[8]
    simInfo2.value    = resultMap[9]
    wwanInfo.value    = resultMap[10]
    lanUserList.value = resultMap[11]
    wifiStatus.value = resultMap[14]
    sysVersion.value = resultMap[15]?.values ?? sysVersion.value
    usbStatus.value = resultMap[16] ?? usbStatus.value
    if (resultMap[17]) applyAirplaneModeValue(resultMap[17].value)
    connectionOk.value = true
  } catch (e: any) {
    connectionOk.value = false
    error.value = e?.message || '请求失败'
    console.error('数据获取失败:', e)
  } finally {
    connectionLoaded.value = true
    loading.value = false
  }
}

function toggleAutoRefresh() {
  autoRefresh.value = !autoRefresh.value;

  if (autoRefresh.value) {
    startAutoRefresh();
    ElMessage.success('已恢复刷新');
  } else {
    stopAutoRefresh();
    ElMessage.warning('已停止刷新');
  }
}

function startAutoRefresh() {
  stopAutoRefresh();
  refreshTimer = window.setInterval(() => {
    fetchAllData();
  }, refreshInterval.value);
}

function stopAutoRefresh() {
  if (refreshTimer) {
    clearInterval(refreshTimer);
    refreshTimer = null;
  }
  if (refreshTimer2) {
    clearInterval(refreshTimer2);
    refreshTimer2 = null;
  }
}

// 每日流量记录：由后端独立采样累计，前端每分钟拉取一次
let trafficDailyTimer: ReturnType<typeof setInterval> | null = null;

function formatTrafficBytes(bytes: number): string {
  if (!bytes || bytes <= 0) return '0 B';
  return formatBytes(bytes);
}

async function loadTrafficDaily() {
  try {
    const res = await axios.get('/api/system/traffic/daily', {
      params: { days: 30 },
    });
    if (res.data?.code === 0 && res.data.data) {
      const payload = res.data.data as TrafficDailyData;
      trafficDaily.value = {
        interface: payload.interface || '',
        updated_at: payload.updated_at || 0,
        today: payload.today ?? { date: '', rx: 0, tx: 0 },
        days: payload.days ?? [],
      };
    }
  } catch (e) {
    console.error('每日流量记录获取失败:', e);
  }
}

function startTrafficDailyRefresh() {
  stopTrafficDailyRefresh();
  void loadTrafficDaily();
  trafficDailyTimer = window.setInterval(loadTrafficDaily, 60000);
}

function stopTrafficDailyRefresh() {
  if (trafficDailyTimer) {
    clearInterval(trafficDailyTimer);
    trafficDailyTimer = null;
  }
}

function handleOpenAdbClick() {
  if (usbStatus?.value.connect != 1) {
    ElMessage.warning('请连接数据线后再试')
    return
  }
  oneClickDebug()
}

function oneClickDebug() {
  ElMessage.info('正在执行操作，请稍候...')

  axios.post('/api/openadb')
    .then(res => {
      // 可以根据后端返回判断是否成功
      const success = res?.data?.code === 0 || res?.data?.success
      setTimeout(() => {
        if (success) {
          ElMessage.success('ADB 调试模式已开启')
        } else {
          ElMessage.error('ADB 开启失败，请重试')
        }
      }, 1500)
    })
    .catch(err => {
      ElMessage.error('请求失败：' + (err?.message || '未知错误'))
    })
}

// Probe only while this homepage is visible; cancel stale requests on leave.
const mmConnectivity = ref<'unknown' | 'online' | 'offline'>('unknown')
const mmConnectivityLabel = computed(() => ({
  unknown: '代理连通性：未检测',
  online: '代理连通性：Google 可达',
  offline: '代理连通性：连续两次检测失败（单次超时 3 秒）',
})[mmConnectivity.value])
let mmConnectivityTimer: ReturnType<typeof setInterval> | null = null
let mmConnectivityRequest: AbortController | null = null
let mmConnectivityFailures = 0

async function probeMmConnectivity() {
  if (mmConnectivityRequest || document.hidden || !mmEntryUnlocked.value) return
  const controller = new AbortController()
  mmConnectivityRequest = controller
  try {
    const res = await axios.get('/api/mihomo/connectivity', {
      signal: controller.signal, timeout: 4000,
    })
    if (!controller.signal.aborted) {
      if (res.data.code !== 0 || typeof res.data.data?.reachable !== 'boolean') {
        mmConnectivityFailures = 0
        mmConnectivity.value = 'unknown'
      } else if (res.data.data.reachable) {
        mmConnectivityFailures = 0
        mmConnectivity.value = 'online'
      } else {
        mmConnectivityFailures = Math.min(mmConnectivityFailures + 1, 2)
        if (mmConnectivityFailures >= 2) mmConnectivity.value = 'offline'
      }
    }
  } catch {
    if (!controller.signal.aborted) {
      mmConnectivityFailures = 0
      mmConnectivity.value = 'unknown'
    }
  } finally {
    if (mmConnectivityRequest === controller) mmConnectivityRequest = null
  }
}

function stopMmConnectivity() {
  if (mmConnectivityTimer) clearInterval(mmConnectivityTimer)
  mmConnectivityTimer = null
  mmConnectivityRequest?.abort()
  mmConnectivityRequest = null
  mmConnectivityFailures = 0
  mmConnectivity.value = 'unknown'
}

function syncMmConnectivity() {
  stopMmConnectivity()
  if (document.hidden || !mmEntryUnlocked.value) return
  void probeMmConnectivity()
  mmConnectivityTimer = setInterval(probeMmConnectivity, 2000)
}

// ─────────────────────────── Mihomo ───────────────────────────

interface MmFileInfo { name: string; desc: string; exists: boolean; size: number; mod_time: string }
interface MmStatusData {
  running: boolean; pid: number; mihomo_dir: string; local_version: string; files: MmFileInfo[]
  binary_version: string; start_time: string; api_reachable: boolean; api_version: string; external_controller: string
  autostart_enabled: boolean
}
interface MmVersionData { remote_version: string; local_version: string; has_update: boolean; installed?: boolean }
interface MmUpdateStatusData {
  state: string; msg: string; file_name: string; file_index: number
  file_total: number; downloaded: number; total: number; percent: number
}
interface MmInstallStatusData {
  state: string; msg: string; downloaded: number; total: number; percent: number
}

const mmDialogVisible = ref(false)

// ─────────────────────────── 修复系统时间 ───────────────────────────
const fixTimeDialogVisible = ref(false)
const fixTimeLoading = ref(false)
const fixTimeRefreshLoading = ref(false)
const fixTimeDeviceInfo = ref('读取中...')
const fixTimeLog = ref('')

async function execLocalCmd(cmd: string, timeout = 60): Promise<{ code: number; data: string; msg: string }> {
  const res = await axios.post<{ code: number; data: string; msg: string }>('/api/system/exec', { cmd, timeout })
  return res.data
}

async function refreshDeviceTime() {
  fixTimeRefreshLoading.value = true
  try {
    const r = await execLocalCmd("echo UTC=$(date -u '+%Y-%m-%d %H:%M:%S'); echo LOC=$(date '+%Y-%m-%d %H:%M:%S %Z'); echo epoch=$(date -u +%s)", 10)
    fixTimeDeviceInfo.value = r.data?.trim() || '未知'
  } catch (e: any) {
    fixTimeDeviceInfo.value = '读取失败: ' + (e.message || e)
  } finally {
    fixTimeRefreshLoading.value = false
  }
}

async function doFixTime() {
  fixTimeLoading.value = true
  fixTimeLog.value = '正在从网络获取真实时间...'
  try {
    const fixScript = [
'get_date() {',
'    for u in http://www.baidu.com http://www.qq.com http://connectivitycheck.gstatic.com/generate_204 http://detectportal.firefox.com; do',
'        d=$(curl -sI --connect-timeout 8 "$u" 2>/dev/null | tr -d "\\r" | grep -i "^date:" | head -1)',
'        [ -z "$d" ] && d=$(wget -q -S -O /dev/null "$u" 2>&1 | tr -d "\\r" | grep -i "date:" | head -1)',
'        d=$(echo "$d" | sed "s/^[^:]*:[[:space:]]*//; s/[[:space:]]*GMT.*//")',
'        [ -n "$d" ] && { echo "$d"; return 0; }',
'    done',
'    return 1',
'}',
'TZSTR="CST-8"',
'TZB64="VFppZjIAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAQAAAAQAAHCAAABDU1QAVFppZjIAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAQAAAAQAAHCAAABDU1QACkNTVC04Cg=="',
'BEFORE=$(date -u "+%Y-%m-%d %H:%M:%S UTC")',
'OLD=$(date -u +%s)',
'NET=$(get_date) || { echo "ERROR: 无法从网络获取时间(检查联网)"; exit 1; }',
'EPOCH=$(date -u -D "%a, %d %b %Y %H:%M:%S" -d "$NET" +%s 2>/dev/null)',
'if [ -z "$EPOCH" ] || [ "$EPOCH" -lt 1700000000 ]; then echo "ERROR: 解析时间失败: $NET"; exit 1; fi',
'date -u -s @"$EPOCH" >/dev/null 2>&1',
'echo "$TZB64" | base64 -d > /etc/localtime.zoneinfo 2>/dev/null',
'if [ -s /etc/localtime.zoneinfo ]; then',
'    ln -sf /etc/localtime.zoneinfo /etc/localtime',
'fi',
'echo "$TZSTR" > /tmp/TZ 2>/dev/null',
'if command -v uci >/dev/null 2>&1; then',
'    uci set system.@system[0].zonename="Asia/Shanghai" 2>/dev/null',
'    uci set system.@system[0].timezone="$TZSTR" 2>/dev/null',
'    uci commit system 2>/dev/null',
'fi',
'[ -x /etc/init.d/zte_topsw_ntp ] && /etc/init.d/zte_topsw_ntp restart >/dev/null 2>&1',
'[ -x /etc/init.d/zte_time_manager ] && /etc/init.d/zte_time_manager restart >/dev/null 2>&1',
'[ -x /etc/init.d/zte_topsw_devui ] && /etc/init.d/zte_topsw_devui restart >/dev/null 2>&1',
'AFTER=$(date -u "+%Y-%m-%d %H:%M:%S UTC")',
'AFTER_LOCAL=$(TZ="$TZSTR" date "+%Y-%m-%d %H:%M:%S")',
'DIFF=$((OLD-EPOCH))',
'echo "网络时间(UTC):   $NET"',
'echo "校正后 UTC:     $AFTER"',
'echo "校正后北京:    $AFTER_LOCAL CST"',
'echo "时区已设为:    Asia/Shanghai (UTC+8)"',
'echo "原偏差:        $DIFF 秒 (约 $((DIFF/3600)) 小时)"',
'echo "DONE"',
    ].join('\n')
    const r = await execLocalCmd(fixScript, 60)
    const output = (r.data || '').trim()
    if (r.code !== 0 || /ERROR:/.test(output) || !/DONE/.test(output)) {
      fixTimeLog.value = output || '无响应'
      ElMessage.error('校正失败')
    } else {
      fixTimeLog.value = output.replace(/\nDONE\s*$/, '')
      ElMessage.success('时间已校正')
      await refreshDeviceTime()
    }
  } catch (e: any) {
    fixTimeLog.value = '请求失败: ' + (e.message || e)
    ElMessage.error('校正失败')
  } finally {
    fixTimeLoading.value = false
  }
}
// ─────────────────────────── Tailscale ───────────────────────────
const tsLoading = ref(false)
const tsRefreshing = ref(false)
const tsInstalling = ref(false)
const tsUninstalling = ref(false)
const tsLog = ref('')
const tsCheckingUpdate = ref(false)
const tsInstallProgress = reactive({ state: 'idle', msg: '', percent: 0, stage: '' })

interface TsStatus {
  installed: boolean
  running: boolean
  version: string
  tsIP: string
  hostname: string
  loginUrl: string
}
const tsStatus = reactive<TsStatus>({
  installed: false, running: false, version: '', tsIP: '', hostname: '', loginUrl: ''
})
const tsRemoteVersion = ref('')
const tsHasUpdate = ref(false)
const tsForm = reactive({
  advertiseRoutes: true,
  acceptRoutes: false,
  snat: true,
})
const tsAutoStart = ref(false)
const tsAutoStartChanging = ref(false)

async function checkTsAutoStart() {
  const r = await execLocalCmd('grep -q "tailscaled.*tailscale-ufi.sock" /etc/rc.local 2>/dev/null && echo on || echo off', 3)
  tsAutoStart.value = /on/.test(r.data || '')
}

async function toggleTsAutoStart(val: boolean) {
  tsAutoStartChanging.value = true
  try {
    const DIR = '/data/plugins/tailscale'
    const cmd = DIR + '/bin/tailscaled'
    if (val) {
      // 先清理所有可能的残留
      await execLocalCmd(
        `sed -i '/# \\[WebSSH\\] Tailscale autostart/d; /tailscaled.*tailscale-ufi\\.sock/d; /echo \\$!.*tailscaled\\.pid/d' /etc/rc.local 2>/dev/null; echo cleaned`,
        5
      )

      // 把启动行写入临时文件（避免 shell 引号和特殊字符问题）
      const startLine = '[ -x ' + cmd + ' ] && { [ -c /dev/net/tun ] || { mkdir -p /dev/net && mknod /dev/net/tun c 10 200 && chmod 600 /dev/net/tun; }; sleep 10; ' + cmd + ' --socket=/tmp/tailscale-ufi.sock --state=' + DIR + '/tailscaled.state --tun=tailscale0 >' + DIR + '/tailscaled.log 2>&1 & echo $! > ' + DIR + '/tailscaled.pid; }'

      const writeScript = [
        'cat > /tmp/ts_rc_line.txt << \'TSEOF\'',
        startLine,
        'TSEOF',
        'echo written',
      ].join('\n')
      const wr = await execLocalCmd(writeScript, 5)
      if (!/written/.test(wr.data || '')) {
        tsAutoStart.value = false
        ElMessage.error('写入临时文件失败')
        return
      }

      // 用 head/tail/cat 拼接方式插入，彻底避免 sed 特殊字符问题
      const insertScript = [
        'EXITLN=$(grep -n "^exit 0" /etc/rc.local 2>/dev/null | tail -1 | cut -d: -f1)',
        'if [ -n "$EXITLN" ] && [ "$EXITLN" -gt 0 ]; then',
        '  head -n $((EXITLN-1)) /etc/rc.local > /tmp/rc_local_new.tmp',
        '  cat /tmp/ts_rc_line.txt >> /tmp/rc_local_new.tmp',
        '  tail -n +$EXITLN /etc/rc.local >> /tmp/rc_local_new.tmp',
        '  mv /tmp/rc_local_new.tmp /etc/rc.local',
        '  chmod +x /etc/rc.local',
        'else',
        '  cat /tmp/ts_rc_line.txt >> /etc/rc.local',
        'fi',
        'rm -f /tmp/ts_rc_line.txt',
        'echo done',
      ].join('\n')
      const r = await execLocalCmd(insertScript, 8)
      if (!/done/.test(r.data || '')) {
        tsAutoStart.value = false
        ElMessage.error('插入自启动行失败')
        return
      }
      tsAutoStart.value = true
      ElMessage.success('已开启自启动')
    } else {
      // 关闭：删除所有包含 tailscaled 的行
      await execLocalCmd(
        `sed -i '/# \\[WebSSH\\] Tailscale autostart/d; /tailscaled.*tailscale-ufi\\.sock/d; /echo \\$!.*tailscaled\\.pid/d; /\\$LINE/d' /etc/rc.local 2>/dev/null; echo done`,
        5
      )
      tsAutoStart.value = false
      ElMessage.success('已关闭自启动')
    }
  } catch (e: any) {
    tsAutoStart.value = !val
    ElMessage.error('操作失败: ' + (e.message || e))
  } finally {
    tsAutoStartChanging.value = false
  }
}

async function refreshTsStatus() {
  tsRefreshing.value = true
  const DIR = '/data/plugins/tailscale'
  try {
    // 1. 检查是否安装
    const r = await execLocalCmd(`[ -x ${DIR}/bin/tailscale ] && echo installed || echo not_installed`, 5)
    tsStatus.installed = /installed/.test(r.data || '')
    if (!tsStatus.installed) {
      tsStatus.running = false
      tsStatus.version = ''
      tsStatus.tsIP = ''
      tsStatus.hostname = ''
      return
    }

    // 2. 获取版本
    const ver = await execLocalCmd(`${DIR}/bin/tailscale version 2>/dev/null | head -n 1`, 5)
    tsStatus.version = (ver.data || '').trim()

    // 3. 检查进程是否存在（PID 文件 + pgrep 兜底）
    const pidChk = await execLocalCmd(
      `PID=$(cat ${DIR}/tailscaled.pid 2>/dev/null); [ -n "$PID" ] && kill -0 "$PID" 2>/dev/null && echo "proc_ok" || (pgrep tailscaled >/dev/null 2>&1 && echo "proc_ok") || echo "proc_notfound"`,
      3
    )
    const procAlive = /proc_ok/.test(pidChk.data || '')

    // 4. 尝试获取 tailscale 状态
    const status = await execLocalCmd(
      `${DIR}/bin/tailscale --socket=/tmp/tailscale-ufi.sock status --json 2>/dev/null`,
      10
    )
    let st: any = {}
    let statusOk = false
    try {
      st = JSON.parse(status.data || '{}')
      statusOk = !!st?.Self?.PublicKey
    } catch { /* 解析失败 */ }

    // 5. 综合判断运行状态
    tsStatus.running = procAlive || statusOk
    if (statusOk) {
      tsStatus.tsIP = st?.Self?.TailscaleIPs?.[0] || ''
      tsStatus.hostname = st?.Self?.HostName || ''
    } else if (!procAlive) {
      tsStatus.tsIP = ''
      tsStatus.hostname = ''
      tsStatus.loginUrl = ''
    }
    // 如果进程存活但状态获取失败，可能是还在初始化中，保留之前的 IP/hostname
    await checkTsAutoStart()
    // 自动检查更新（静默，不弹提示）
    if (tsStatus.installed) {
      try {
        const r = await axios.get('/api/tailscale/check-update')
        if (r.data.code === 0) {
          tsRemoteVersion.value = r.data.data.remote_version || ''
          tsHasUpdate.value = r.data.data.has_update
        }
      } catch { /* 静默失败 */ }
    }
  } catch (e: any) {
    ElMessage.error('获取状态失败: ' + (e.message || e))
  } finally {
    tsRefreshing.value = false
  }
}

async function checkTsUpdate() {
  tsCheckingUpdate.value = true
  try {
    const r = await axios.get('/api/tailscale/check-update')
    if (r.data.code === 0) {
      tsRemoteVersion.value = r.data.data.remote_version || ''
      tsHasUpdate.value = r.data.data.has_update
      if (!tsHasUpdate.value && tsStatus.installed) {
        ElMessage.success('已是最新版本')
      }
    } else {
      ElMessage.error(r.data.msg || '检查更新失败')
    }
  } catch (e: any) {
    ElMessage.error('检查更新失败: ' + (e.message || e))
  } finally {
    tsCheckingUpdate.value = false
  }
}

async function installTailscale() {
  tsInstalling.value = true
  tsInstallProgress.state = 'downloading'; tsInstallProgress.percent = 0; tsInstallProgress.msg = '正在准备...'; tsInstallProgress.stage = 'download'
  try {
    // 发起安装（后台执行）
    const r = await axios.post('/api/tailscale/install', { action: 'install' })
    if (r.data.code !== 0) {
      ElMessage.error(r.data.msg || '启动安装失败')
      tsInstalling.value = false
      return
    }
    // 监听 SSE 进度
    await pollTsInstallProgress()
    if (tsInstallProgress.state === 'done') {
      ElMessage.success('Tailscale 安装成功')
      tsLog.value = tsInstallProgress.msg
      await refreshTsStatus()
      await checkTsUpdate()
    } else {
      ElMessage.error(tsInstallProgress.msg || '安装失败')
      tsLog.value = tsInstallProgress.msg
    }
  } catch (e: any) {
    ElMessage.error('安装失败: ' + (e.message || e))
  } finally {
    tsInstalling.value = false
  }
}

async function updateTailscale() {
  try {
    await ElMessageBox.confirm(
      `将更新 Tailscale 到 ${tsRemoteVersion.value}，更新期间服务会中断。`,
      '确认更新',
      { confirmButtonText: '更新', cancelButtonText: '取消', type: 'warning' }
    )
  } catch { return }
  tsInstalling.value = true
  tsInstallProgress.state = 'downloading'; tsInstallProgress.percent = 0; tsInstallProgress.msg = '正在准备...'; tsInstallProgress.stage = 'download'
  try {
    const r = await axios.post('/api/tailscale/install', { action: 'update' })
    if (r.data.code !== 0) {
      ElMessage.error(r.data.msg || '启动更新失败')
      tsInstalling.value = false
      return
    }
    await pollTsInstallProgress()
    if (tsInstallProgress.state === 'done') {
      ElMessage.success('Tailscale 更新成功')
      tsLog.value = tsInstallProgress.msg
      tsHasUpdate.value = false
      await refreshTsStatus()
    } else {
      ElMessage.error(tsInstallProgress.msg || '更新失败')
      tsLog.value = tsInstallProgress.msg
    }
  } catch (e: any) {
    ElMessage.error('更新失败: ' + (e.message || e))
  } finally {
    tsInstalling.value = false
  }
}

async function pollTsInstallProgress() {
  const evtSource = new EventSource('/api/tailscale/install/progress')
  await new Promise<void>((resolve) => {
    evtSource.onmessage = (e) => {
      try {
        const data = JSON.parse(e.data)
        tsInstallProgress.state = data.state || 'idle'
        tsInstallProgress.msg = data.msg || ''
        tsInstallProgress.percent = data.percent ?? 0
        tsInstallProgress.stage = data.stage || ''
        if (['done', 'failed', 'canceled', 'idle'].includes(data.state)) {
          evtSource.close()
          resolve()
        }
      } catch { /* ignore parse errors */ }
    }
    evtSource.onerror = () => {
      evtSource.close()
      resolve()
    }
    // 超时兜底
    setTimeout(() => { evtSource.close(); resolve() }, 300000)
  })
}

async function uninstallTailscale() {
  try {
    await ElMessageBox.confirm(
      '确定要卸载 Tailscale 吗？所有配置和状态将被删除。',
      '确认卸载',
      { confirmButtonText: '卸载', cancelButtonText: '取消', type: 'warning' }
    )
  } catch { return }
  tsUninstalling.value = true
  try {
    const r = await axios.post('/api/tailscale/uninstall')
    if (r.data.code === 0) {
      tsStatus.installed = false
      tsStatus.running = false
      tsStatus.version = ''
      tsStatus.tsIP = ''
      tsStatus.hostname = ''
      tsStatus.loginUrl = ''
      tsRemoteVersion.value = ''
      tsHasUpdate.value = false
      ElMessage.success('已卸载')
    } else {
      ElMessage.error(r.data.msg || '卸载失败')
    }
  } catch (e: any) {
    ElMessage.error('卸载失败: ' + (e.message || e))
  } finally {
    tsUninstalling.value = false
  }
}

async function startTailscale() {
  tsLoading.value = true
  tsLog.value = ''
  try {
    const DIR = '/data/plugins/tailscale'

    // 1. 检查 /dev/net/tun
    const tunChk = await execLocalCmd(
      '[ -c /dev/net/tun ] && echo "tun_ok" || { mkdir -p /dev/net && mknod /dev/net/tun c 10 200 2>/dev/null && chmod 600 /dev/net/tun 2>/dev/null; [ -c /dev/net/tun ] && echo "tun_created" || echo "tun_fail"; }',
      5
    )
    tsLog.value += `TUN: ${(tunChk.data || '').trim()}\n`

    // 2. 检查是否已在运行（通过 PID 文件 + pgrep 双重确认）
    const pidChk = await execLocalCmd(
      `PID=$(cat ${DIR}/tailscaled.pid 2>/dev/null); [ -n "$PID" ] && kill -0 "$PID" 2>/dev/null && echo "pid_ok $PID" || echo "pid_notfound"`,
      3
    )
    if (/pid_ok/.test(pidChk.data || '')) {
      tsLog.value += '进程已在运行\n'
      ElMessage.info('tailscaled 已在运行')
      await refreshTsStatus()
      return
    }

    // 3. 写启动脚本到文件，彻底避免 shell 引号嵌套问题
    const startSh = `#!/bin/sh
DIR="${DIR}"
BIN="$DIR/bin/tailscaled"
[ -x "$BIN" ] || { echo "no_bin"; exit 1; }
mkdir -p "$DIR"
nohup "$BIN" --socket=/tmp/tailscale-ufi.sock --state="$DIR/tailscaled.state" --tun=tailscale0 >"$DIR/tailscaled.log" 2>&1 &
echo $! > "$DIR/tailscaled.pid"
echo "started $!"
`
    await execLocalCmd(
      `cat > ${DIR}/start.sh << 'EOFSCRIPT'
${startSh}EOFSCRIPT
chmod +x ${DIR}/start.sh`,
      5
    )

    // 4. 执行启动脚本
    const r = await execLocalCmd(`/bin/sh ${DIR}/start.sh`, 5)
    const out = (r.data || '').trim()
    tsLog.value += `${out}\n`

    if (!/started/.test(out)) {
      tsLog.value += '启动脚本执行失败\n'
      ElMessage.error('启动失败')
      return
    }

    // 5. 等待进程稳定
    tsLog.value += '等待进程稳定...\n'
    let alive = false
    for (let i = 0; i < 10; i++) {
      await new Promise(r => setTimeout(r, 1000))
      const check = await execLocalCmd(
        `PID=$(cat ${DIR}/tailscaled.pid 2>/dev/null); [ -n "$PID" ] && kill -0 "$PID" 2>/dev/null && echo "alive $PID" || echo "dead"`,
        3
      )
      if (/alive/.test(check.data || '')) {
        alive = true
        tsLog.value += `进程已稳定运行 (PID: ${(check.data || '').match(/\d+/)?.[0] || '?'})\n`
        break
      }
    }
    if (!alive) {
      const log = await execLocalCmd(`cat ${DIR}/tailscaled.log 2>/dev/null | tail -n 10`, 5)
      tsLog.value += '进程未存活，日志:\n' + (log.data || '无日志') + '\n'
      ElMessage.error('进程启动后未保持运行')
      return
    }

    // 6. 等待 tailscaled 初始化（需要更长时间）
    tsLog.value += '等待初始化...\n'
    await new Promise(r => setTimeout(r, 6000))

    // 7. 检查状态
    await refreshTsStatus()

    if (tsStatus.running) {
      ElMessage.success('启动成功')
    } else {
      // tailscaled 可能还在初始化中，再检查一次日志
      const log = await execLocalCmd(`cat ${DIR}/tailscaled.log 2>/dev/null | tail -n 15`, 5)
      tsLog.value += '进程已启动，状态获取中。日志:\n' + (log.data || '无日志') + '\n'
      ElMessage.warning('进程已启动，请稍后刷新状态')
    }
  } catch (e: any) {
    tsLog.value += '异常: ' + (e.message || e) + '\n'
    ElMessage.error('启动失败: ' + (e.message || e))
  } finally {
    tsLoading.value = false
  }
}

async function stopTailscale() {
  tsLoading.value = true
  tsLog.value = ''
  try {
    const DIR = '/data/plugins/tailscale'
    const script = [
      `PID=$(cat ${DIR}/tailscaled.pid 2>/dev/null)`,
      '[ -n "$PID" ] && kill "$PID" 2>/dev/null',
      'sleep 2',
      '[ -n "$PID" ] && kill -0 "$PID" 2>/dev/null && { kill -9 "$PID" 2>/dev/null; sleep 1; }',
      '[ -n "$PID" ] && kill -0 "$PID" 2>/dev/null && echo "still_running" || echo "stopped"',
      `rm -f ${DIR}/tailscaled.pid`,
    ].join('\n')
    const r = await execLocalCmd(script, 10)
    const out = (r.data || '').trim()
    tsLog.value += out + '\n'
    if (out.includes('stopped')) {
      ElMessage.success('已停止')
    } else {
      ElMessage.warning('停止信号已发送')
    }
    tsStatus.running = false
    tsStatus.tsIP = ''
    tsStatus.hostname = ''
    tsStatus.loginUrl = ''
  } catch (e: any) {
    tsLog.value += '停止异常: ' + (e.message || e) + '\n'
    ElMessage.error('停止失败: ' + (e.message || e))
  } finally {
    tsLoading.value = false
  }
}

async function loginTailscale() {
  tsLoading.value = true
  tsLog.value = ''
  const DIR = '/data/plugins/tailscale'
  try {
    // 1. 确保 tailscaled 在运行
    const pidChk = await execLocalCmd(
      `PID=$(cat ${DIR}/tailscaled.pid 2>/dev/null); [ -n "$PID" ] && kill -0 "$PID" 2>/dev/null && echo "proc_ok" || echo "proc_notfound"`,
      3
    )
    if (!/proc_ok/.test(pidChk.data || '')) {
      tsLog.value = 'tailscaled 未运行，请先启动\n'
      ElMessage.warning('请先启动 tailscaled')
      return
    }

    // 2. 在后台运行 tailscale up，输出到文件
    const hostname = 'ufi-' + (Math.random().toString(36).substring(2, 8))
    const loginScript = [
      `cd ${DIR}`,
      `nohup ${DIR}/bin/tailscale --socket=/tmp/tailscale-ufi.sock up --hostname=${hostname} --advertise-routes=192.168.98.0/24 --accept-routes=false --ssh=false >${DIR}/login.log 2>&1 &`,
      'echo "login_bg_started"',
    ].join('\n')
    await execLocalCmd(loginScript, 5)

    // 3. 等待 tailscale up 输出登录链接
    tsLog.value += '等待登录链接生成...\n'
    let url = ''
    for (let i = 0; i < 15; i++) {
      await new Promise(r => setTimeout(r, 1000))
      const logCheck = await execLocalCmd(
        `cat ${DIR}/login.log 2>/dev/null | grep -oE "https://login\\.tailscale\\.com/[^[:space:]]+" | head -n 1`,
        5
      )
      const found = (logCheck.data || '').trim()
      if (found.startsWith('https://')) {
        url = found
        break
      }
      // 检查是否已经完成（无需登录或已登录）
      const doneCheck = await execLocalCmd(
        `cat ${DIR}/login.log 2>/dev/null | tail -n 3`,
        3
      )
      const doneOut = (doneCheck.data || '')
      if (doneOut.includes('Success') || doneOut.includes('Already')) {
        tsLog.value += '已登录或无需重新登录\n'
        ElMessage.success('登录状态正常')
        await refreshTsStatus()
        return
      }
    }

    if (url) {
      tsStatus.loginUrl = url
      tsLog.value += `登录链接: ${url}\n请复制到浏览器打开授权\n`
      ElMessage.success('登录链接已生成')
    } else {
      const log = await execLocalCmd(`cat ${DIR}/login.log 2>/dev/null | tail -n 20`, 5)
      tsLog.value += '未获取到登录链接，日志:\n' + (log.data || '无日志') + '\n'
      ElMessage.error('获取登录链接失败')
    }
    await refreshTsStatus()
  } catch (e: any) {
    tsLog.value += '登录异常: ' + (e.message || e) + '\n'
    ElMessage.error('登录失败')
  } finally {
    tsLoading.value = false
  }
}

async function logoutTailscale() {
  tsLoading.value = true
  try {
    await execLocalCmd('/data/plugins/tailscale/bin/tailscale --socket=/tmp/tailscale-ufi.sock logout 2>&1', 10)
    tsStatus.loginUrl = ''
    ElMessage.success('已登出')
    await refreshTsStatus()
  } catch (e: any) {
    ElMessage.error('登出失败: ' + (e.message || e))
  } finally {
    tsLoading.value = false
  }
}

function copyTsLoginUrl() {
  if (!tsStatus.loginUrl) return
  navigator.clipboard.writeText(tsStatus.loginUrl).then(() => ElMessage.success('已复制')).catch(() => ElMessage.error('复制失败'))
}

// ─────────────────────────── SIM 切卡 ───────────────────────────
const simSwitching = ref(false)
const simSwitchingTo = ref('')
const simRefreshing = ref(false)
const simNetInfo = ref('检测中...')
const simLog = ref('')
const simCdSec = ref(0)
let simCdTimer: ReturnType<typeof setInterval> | null = null

const OP_NAME_MAP: Record<string, string> = {
  'CMCC': '中国移动', 'CHINA MOBILE': '中国移动', 'MOBILE': '中国移动',
  'CUCC': '中国联通', 'CHINA UNICOM': '中国联通', 'UNICOM': '中国联通',
  'CT': '中国电信', 'CHINA TELECOM': '中国电信', 'TELECOM': '中国电信',
  'CBN': '中国广电', 'CHINA BROADCAST': '中国广电', 'BROADCAST': '中国广电',
  'CM': '中国移动', 'CU': '中国联通', 'CTCC': '中国电信',
}
function mapOpName(op: string): string {
  if (!op) return '未知'
  const upper = op.toUpperCase().trim()
  return OP_NAME_MAP[upper] || OP_NAME_MAP[upper.replace(/\s+/g, ' ')] || op
}

// 通过 ubus 发送 AT 指令（G5Pro 无标准 AT 串口，需走 ubus）
async function ubusSendAt(cmd: string, timeout = 5): Promise<string> {
  const r = await execLocalCmd(
    `ubus call zwrt_zte_mdm.api send_at_cmd '{"at_cmd":"${cmd}","timeout":"${timeout}"}' 2>/dev/null || echo '{"result":-1}'`,
    timeout + 3
  )
  return (r.data || '').trim()
}

async function refreshSimStatus() {
  simRefreshing.value = true
  try {
    // 优先通过 ubus 获取 SIM 信息（中兴 G5Pro 的原生接口）
    const ubusR = await execLocalCmd(
      `ubus call zwrt_zte_mdm.api get_sim_info '{}' 2>/dev/null || echo "ubus_fail"`,
      5
    )
    try {
      const d = JSON.parse((ubusR.data || '').trim())
      if (d.sim_states || d.Operator || d.sim_iccid) {
        const states = d.sim_states || '未知'
        const op = mapOpName(d.Operator)
        const iccid = d.sim_iccid || ''
        const pinSt = d.pin_status === '1' ? ' | PIN锁定' : ''
        simNetInfo.value = `运营商: ${op} | SIM: ${states}${pinSt} | ICCID: ${iccid.slice(-4)}`
        return
      }
    } catch { /* ubus 失败，降级到 goform */ }

    // 降级：通过 goform 获取
    const r = await execLocalCmd(
      "curl -s 'http://127.0.0.1/api/goform/goform_get_cmd_process?isTest=false&cmd=network_type,network_provider_fullname' 2>/dev/null",
      8
    )
    const raw = (r.data || '').trim()
    try {
      const d = JSON.parse(raw)
      const nt = d.network_type
      const np = mapOpName(d.network_provider_fullname)
      const netMap: Record<string, string> = {
        '0': '无网络', '7': 'LTE', '13': 'LTE', '15': 'TD-LTE',
        '16': 'NR SA', '17': 'NR NSA', '19': 'NR', '20': 'NSA', '21': 'SA'
      }
      const desc = netMap[String(nt)] || (nt ? `类型${nt}` : '未知')
      simNetInfo.value = `当前: ${np} | ${desc}`
    } catch {
      simNetInfo.value = '读取失败'
    }
  } catch (e: any) {
    simNetInfo.value = '读取失败: ' + (e.message || e)
  } finally {
    simRefreshing.value = false
  }
}

async function switchSim(pin: string, name: string) {
  simSwitching.value = true
  simSwitchingTo.value = name
  simLog.value = `正在切换到${name}...\n`
  try {
    // 检查 root
    const rootChk = await execLocalCmd('id -u', 3)
    if ((rootChk.data || '').trim() !== '0') {
      simLog.value += 'ERROR: 需要 root 权限\n'
      ElMessage.error('需要 root 权限')
      return
    }

    // 检测当前网络（优先 ubus）
    simLog.value += '检测当前网络...\n'
    const netR = await execLocalCmd(
      `ubus call zwrt_zte_mdm.api get_sim_info '{}' 2>/dev/null || echo "{}"`,
      5
    )
    try {
      const d = JSON.parse((netR.data || '').trim())
      const cur = mapOpName(d.Operator || '')
      const isTarget = cur.includes(name)
      if (isTarget) {
        simLog.value += `当前已是${name}网络，无需切换\n`
        ElMessage.info(`当前已是${name}网络`)
        return
      }
      simLog.value += `当前: ${cur}\n`
    } catch { /* 忽略 */ }

    // 关键步骤：设置 PIN 无需解码（飞猫 APP 同款流程）
    simLog.value += '设置 PIN 明文模式...\n'
    const decodeR = await execLocalCmd(
      `ubus call zwrt_zte_mdm.api zwrt_mdm_uci_set '{"option":"pin_no_need_decode","value":"1"}' 2>&1`,
      5
    )
    simLog.value += `响应: ${(decodeR.data || '').trim()}\n`
    if ((decodeR.data || '').includes('error') || (decodeR.data || '').includes('-1')) {
      simLog.value += 'PIN 明文模式设置失败，将尝试加密方式\n'
    }

    // 执行切卡：sim_change_pin_mode + PIN 明文（飞猫 APP 方式）
    simLog.value += `发送切卡指令 (PIN: ${pin})...\n`
    const enableR = await execLocalCmd(
      `ubus call zwrt_zte_mdm.api sim_change_pin_mode '{"pin_num_m":"${pin}","pin_mode":1}' 2>&1`,
      10
    )
    const resp = (enableR.data || '').trim()
    simLog.value += `响应: ${resp}\n`

    let switchOk = (resp.includes('"result":0') || resp.includes('"result": 0'))

    // 如果明文方式失败，尝试 AES 加密方式（官方 Web 后台方式）
    if (!switchOk) {
      simLog.value += '明文方式失败，尝试 AES 加密...\n'
      const keyR = await execLocalCmd(
        `cat /usr/www/js/common_service_rpc.js 2>/dev/null | grep -oE '[0-9a-fA-F]{32}' | sort -u; ` +
        `cat /usr/www/js/service_rpc.js 2>/dev/null | grep -oE '[0-9a-fA-F]{32}' | sort -u; ` +
        `grep -oE 'Hex\\.parse\\("[0-9a-fA-F]{32}"\\)' /usr/www/js/*.js 2>/dev/null | grep -oE '[0-9a-fA-F]{32}' | sort -u`,
        8
      )
      const allKeys = (keyR.data || '').trim().split('\n').filter(k => /^[0-9a-fA-F]{32}$/.test(k))
      const keySet = new Set([...allKeys])
      simLog.value += `找到 ${keySet.size} 个候选密钥\n`

      for (const aesKey of keySet) {
        const encR = await execLocalCmd(
          `PIN='${pin}'; KEY='${aesKey}'; ` +
          `IV=$(dd if=/dev/urandom bs=16 count=1 2>/dev/null | xxd -p | tr -d '\\n'); ` +
          `ENC=$(echo -n "$PIN" | openssl enc -aes-128-cbc -K "$KEY" -iv "$IV" 2>/dev/null | xxd -p | tr -d '\\n'); ` +
          `echo "m${IV}${ENC}"`,
          5
        )
        const encryptedPin = (encR.data || '').trim()
        if (!encryptedPin.startsWith('m') || encryptedPin.length < 20) continue

        simLog.value += `尝试密钥 ${aesKey.slice(0, 8)}...\n`
        const r2 = await execLocalCmd(
          `ubus call zwrt_zte_mdm.api sim_change_pin_mode '{"pin_num_m":"${encryptedPin}","pin_mode":1}' 2>&1`,
          10
        )
        if ((r2.data || '').includes('"result":0') || (r2.data || '').includes('"result": 0')) {
          simLog.value += '切卡成功！\n'
          switchOk = true
          break
        }
      }
    }

    if (!switchOk) {
      simLog.value += '切卡失败\n'
      ElMessage.error(`切换${name}失败`)
      return
    }

    ElMessage.success(`已切换到${name}，等待网络恢复...`)

    // 等待网络恢复
    simLog.value += '等待网络恢复...\n'
    for (let i = 0; i < 20; i++) {
      await new Promise(r => setTimeout(r, 3000))
      const ur = await execLocalCmd(
        `ubus call zwrt_zte_mdm.api get_sim_info '{}' 2>/dev/null`,
        5
      )
      try {
        const d = JSON.parse((ur.data || '').trim())
        if (d.sim_states === 'sim ready' && d.Operator) {
          const op = mapOpName(d.Operator)
          simLog.value += `网络已恢复 (${op}, ICCID末四位: ${(d.sim_iccid || '').slice(-4)})\n`
          break
        }
      } catch { /* */ }
    }

    // 后台校准时间
    simLog.value += '校准系统时间...\n'
    const timeScript = [
      'for i in 1 2 3; do',
      '  curl -sI --connect-timeout 5 http://www.baidu.com 2>/dev/null | grep -i "^date:" | head -1 | sed "s/^[^:]*:[[:space:]]*//; s/[[:space:]]*GMT.*//" > /tmp/ts_date.txt',
      '  D=$(cat /tmp/ts_date.txt 2>/dev/null)',
      '  [ -n "$D" ] && { EPOCH=$(date -u -D "%a, %d %b %Y %H:%M:%S" -d "$D" +%s 2>/dev/null); [ -n "$EPOCH" ] && [ "$EPOCH" -gt 1700000000 ] && date -u -s @"$EPOCH" >/dev/null 2>&1 && echo "time_synced" && break; }',
      '  sleep 3',
      'done',
    ].join('\n')
    const tr = await execLocalCmd(timeScript, 30)
    if ((tr.data || '').includes('time_synced')) {
      simLog.value += '时间校准成功\n'
    } else {
      simLog.value += '时间校准失败\n'
    }

    simLog.value += '切卡完成\n'
    ElMessage.success(`切换${name}完成`)
    await refreshSimStatus()

    // 30 秒冷却
    simCdSec.value = 30
    if (simCdTimer) clearInterval(simCdTimer)
    simCdTimer = setInterval(() => {
      simCdSec.value--
      if (simCdSec.value <= 0) {
        simCdSec.value = 0
        if (simCdTimer) { clearInterval(simCdTimer); simCdTimer = null }
      }
    }, 1000)
  } catch (e: any) {
    simLog.value += '异常: ' + (e.message || e) + '\n'
    ElMessage.error('切卡异常')
  } finally {
    simSwitching.value = false
    simSwitchingTo.value = ''
  }
}

const mmActiveTab = ref('overview')
const mmLoadingStatus = ref(false)
const mmControlling = ref('')
const mmControlOutput = ref('')
const mmControlOutputEl = ref<HTMLElement | null>(null)
let mmControlSource: EventSource | null = null
const mmCheckingVersion = ref(false)
const mmBinaryChecking = ref(false)
const mmConfigLoading = ref(false)
const mmConfigSaving = ref(false)
const mmConfigChecking = ref(false)
const mmConfigText = ref('')
const mmConfigError = ref('')
const mmConfigCheckOutput = ref('')
const mmUninstalling = ref('')
const mmAutostartChanging = ref(false)
const mmEntryUnlocked = ref(false)
let mmUpdatePollTimer: ReturnType<typeof setInterval> | null = null
let mmInstallPollTimer: ReturnType<typeof setInterval> | null = null
let mmGateClickCount = 0
let mmGateClickTimer: ReturnType<typeof setTimeout> | null = null

const mmStatus = reactive<MmStatusData>({
  running: false, pid: 0, mihomo_dir: '/data/kano_plugins/mihomo', local_version: '',
  files: [], binary_version: '', start_time: '', api_reachable: false, api_version: '', external_controller: '',
  autostart_enabled: false
})
const mmVersionInfo = reactive<MmVersionData>({
  remote_version: '', local_version: '', has_update: false, installed: true
})
const mmUpdateStatus = reactive<MmUpdateStatusData>({
  state: 'idle', msg: '', file_name: '', file_index: 0, file_total: 0, downloaded: 0, total: 0, percent: 0
})
const mmBinaryVersionInfo = reactive<MmVersionData>({
  remote_version: '', local_version: '', has_update: false, installed: true
})
const mmInstallStatus = reactive<MmInstallStatusData>({
  state: 'idle', msg: '', downloaded: 0, total: 0, percent: 0
})

const mmGate = (() => {
  const decode = (codes: number[], key: number) => String.fromCharCode(...codes.map(code => code ^ key))
  return {
    cookie: decode([58, 63, 54, 58, 56, 58, 10, 52, 55, 59, 58, 48, 62, 49], 87),
    pass: decode([64, 64, 3, 5], 53),
  }
})()

function getCookieValue(name: string): string {
  const prefix = `${encodeURIComponent(name)}=`
  return document.cookie
    .split(';')
    .map(item => item.trim())
    .find(item => item.startsWith(prefix))
    ?.slice(prefix.length) || ''
}

function setCookieValue(name: string, value: string, maxAgeSeconds: number) {
  document.cookie = `${encodeURIComponent(name)}=${encodeURIComponent(value)}; max-age=${maxAgeSeconds}; path=/; SameSite=Lax`
}

function initMmEntryState() {
  mmEntryUnlocked.value = getCookieValue(mmGate.cookie) === '1'
  cellLookupUnlocked.value = mmEntryUnlocked.value
  if (mmEntryUnlocked.value) loadMmStatus()
}

async function handleUptimeSecretClick() {
  if (mmEntryUnlocked.value) {
    // 已解锁，同时切换到小区查询
    cellLookupUnlocked.value = true
    return
  }
  mmGateClickCount += 1
  if (mmGateClickTimer) clearTimeout(mmGateClickTimer)
  mmGateClickTimer = setTimeout(() => {
    mmGateClickCount = 0
    mmGateClickTimer = null
  }, 1800)

  if (mmGateClickCount < 5) return
  mmGateClickCount = 0
  if (mmGateClickTimer) {
    clearTimeout(mmGateClickTimer)
    mmGateClickTimer = null
  }

  try {
    const { value } = await ElMessageBox.prompt('输入神秘代码', '哦豁', {
      inputType: 'password',
      confirmButtonText: '确认',
      cancelButtonText: '取消',
      inputPattern: /.+/,
      inputErrorMessage: '输入神秘代码',
      closeOnClickModal: false,
    })
    if (value !== mmGate.pass) {
      ElMessage.error('密码错误')
      return
    }
    mmEntryUnlocked.value = true
    cellLookupUnlocked.value = true
    setCookieValue(mmGate.cookie, '1', 180 * 24 * 60 * 60)
    loadMmStatus()
    ElMessage.success('你发现了秘密通道！')
  } catch {
    // canceled
  }
}

const mmUpdateLabel = computed(() => (({
  downloading: '下载中', done: '已完成', failed: '失败', canceled: '已取消'
} as Record<string, string>)[mmUpdateStatus.state] ?? mmUpdateStatus.state))

const mmUpdateTagType = computed(() => (({
  downloading: 'primary', done: 'success', failed: 'danger', canceled: 'info'
} as Record<string, string>)[mmUpdateStatus.state] ?? 'info') as any)

const mmInstallLabel = computed(() => (({
  downloading: '下载中', done: '已完成', failed: '失败', canceled: '已取消'
} as Record<string, string>)[mmInstallStatus.state] ?? mmInstallStatus.state))

const mmInstallTagType = computed(() => (({
  downloading: 'primary', done: 'success', failed: 'danger', canceled: 'info'
} as Record<string, string>)[mmInstallStatus.state] ?? 'info') as any)

async function loadMmStatus() {
  mmLoadingStatus.value = true
  try {
    const res = await axios.get('/api/mihomo/status')
    if (res.data.code === 0) Object.assign(mmStatus, res.data.data)
  } catch { /* ignore */ } finally {
    mmLoadingStatus.value = false
  }
}

async function setMmAutostart(enabled: boolean) {
  mmAutostartChanging.value = true
  try {
    const res = await axios.post('/api/mihomo/autostart', { enabled })
    if (res.data.code === 0) {
      mmStatus.autostart_enabled = enabled
      ElMessage.success(enabled ? '已开启开机自启' : '已关闭开机自启')
    } else {
      ElMessage.error(res.data.msg || '设置失败')
      mmStatus.autostart_enabled = !enabled
    }
  } catch {
    ElMessage.error('请求失败')
    mmStatus.autostart_enabled = !enabled
  } finally {
    mmAutostartChanging.value = false
  }
}

function openMmDialog() {
  mmDialogVisible.value = true
  mmActiveTab.value = 'overview'
  loadMmStatus()
}

// 切换到配置文件 tab 时自动加载
watch(mmActiveTab, (tab) => {
  if (tab === 'config' && mmConfigText.value === '') {
    loadMmConfig()
  }
})

// ── frpc 内网穿透函数 ──

async function loadFrpcStatus() {
  frpc.loading = true;
  try {
    const res = await axios.get('/api/frpc/status');
    if (res.data.code === 0) {
      const d = res.data.data || {};
      frpc.installed = !!d.installed;
      frpc.running = !!d.running;
      frpc.pid = d.pid || 0;
      frpc.version = d.version || '';
      frpc.apiReachable = !!d.apiReachable;
      frpc.apiAddr = d.apiAddr || '';
      frpc.autostartEnabled = !!d.autostartEnabled;
      frpc.configExists = !!d.configExists;
    } else {
      ElMessage.error(res.data.msg || '获取 frpc 状态失败');
    }
  } catch (e: any) {
    ElMessage.error('请求失败: ' + (e.message ?? e));
  } finally {
    frpc.loading = false;
  }
}

async function frpcControl(action: string) {
  frpc.controlLoading = true;
  try {
    const res = await axios.post('/api/frpc/control', { action });
    if (res.data.code === 0) {
      ElMessage.success(action + ' 成功');
      await loadFrpcStatus();
      if (action !== 'uninstall') {
        loadFrpcProxies();
        loadFrpcConfig();
      }
    } else {
      ElMessage.error(res.data.msg || action + ' 失败');
    }
  } catch (e: any) {
    ElMessage.error('请求失败: ' + (e.message ?? e));
  } finally {
    frpc.controlLoading = false;
  }
}

async function loadFrpcProxies() {
  frpc.proxiesLoading = true;
  try {
    const res = await axios.get('/api/frpc/proxies');
    if (res.data.code === 0) {
      frpc.proxies = res.data.data || [];
    } else {
      ElMessage.error(res.data.msg || '获取代理列表失败');
    }
  } catch (e: any) {
    frpc.proxies = [];
    ElMessage.error('请求失败: ' + (e.message ?? e));
  } finally {
    frpc.proxiesLoading = false;
  }
}

async function addFrpcProxy() {
  if (!frpcNewProxy.name.trim()) {
    ElMessage.warning('请填写代理名称');
    return;
  }
  frpc.proxyAdding = true;
  try {
    const payload: any = {
      name: frpcNewProxy.name.trim(),
      type: frpcNewProxy.type,
      localIP: frpcNewProxy.localIP || '127.0.0.1',
      localPort: frpcNewProxy.localPort,
      remotePort: frpcNewProxy.remotePort,
    };
    if (frpcNewProxy.customDomains) payload.customDomains = frpcNewProxy.customDomains;
    if (frpcNewProxy.subdomain) payload.subdomain = frpcNewProxy.subdomain;
    const res = await axios.post('/api/frpc/proxies', payload);
    if (res.data.code === 0) {
      ElMessage.success('代理添加成功');
      frpcAddDialogVisible.value = false;
      await loadFrpcProxies();
      await loadFrpcConfig();
    } else {
      ElMessage.error(res.data.msg || '添加代理失败');
    }
  } catch (e: any) {
    ElMessage.error('请求失败: ' + (e.message ?? e));
  } finally {
    frpc.proxyAdding = false;
  }
}

async function deleteFrpcProxy(name: string) {
  try {
    await ElMessageBox.confirm(`确定要删除代理「${name}」吗？`, '删除确认', {
      confirmButtonText: '删除',
      cancelButtonText: '取消',
      type: 'warning',
    });
  } catch {
    return; // 用户取消
  }
  try {
    const res = await axios.delete('/api/frpc/proxies', { data: { name } });
    if (res.data.code === 0) {
      ElMessage.success('已删除');
      await loadFrpcProxies();
      await loadFrpcConfig();
    } else {
      ElMessage.error(res.data.msg || '删除失败');
    }
  } catch (e: any) {
    ElMessage.error('请求失败: ' + (e.message ?? e));
  }
}

async function loadFrpcConfig() {
  try {
    const res = await axios.get('/api/frpc/config');
    if (res.data.code === 0) {
      frpc.configContent = res.data.data || '';
    }
  } catch (e: any) {
    // 静默失败，配置内容保留原样
  }
}

async function saveFrpcConfig() {
  frpc.configSaving = true;
  try {
    const res = await axios.put('/api/frpc/config', { content: frpc.configContent });
    if (res.data.code === 0) {
      ElMessage.success('配置已保存');
    } else {
      ElMessage.error(res.data.msg || '保存失败');
    }
  } catch (e: any) {
    ElMessage.error('请求失败: ' + (e.message ?? e));
  } finally {
    frpc.configSaving = false;
  }
}

async function setFrpcAutostart(val: boolean) {
  frpc.autostartChanging = true;
  try {
    const res = await axios.post('/api/frpc/autostart', { enabled: val });
    if (res.data.code === 0) {
      frpc.autostartEnabled = val;
      ElMessage.success(val ? '已开启自启动' : '已关闭自启动');
    } else {
      ElMessage.error(res.data.msg || '设置失败');
      frpc.autostartEnabled = !val;
    }
  } catch (e: any) {
    ElMessage.error('请求失败: ' + (e.message ?? e));
    frpc.autostartEnabled = !val;
  } finally {
    frpc.autostartChanging = false;
  }
}

async function installFrpc() {
  frpc.loading = true;
  frpcInstallProgress.state = 'downloading'; frpcInstallProgress.percent = 0; frpcInstallProgress.msg = '正在准备...'; frpcInstallProgress.stage = 'download';
  try {
    const r = await axios.post('/api/frpc/install', { action: 'install' });
    if (r.data.code !== 0) {
      ElMessage.error(r.data.msg || '启动安装失败');
      frpc.loading = false;
      return;
    }
    await pollFrpcInstallProgress();
    if (frpcInstallProgress.state === 'done') {
      ElMessage.success('frpc 安装成功');
      await loadFrpcStatus();
    } else {
      ElMessage.error(frpcInstallProgress.msg || '安装失败');
    }
  } catch (e: any) {
    ElMessage.error('安装失败: ' + (e.message || e));
  } finally {
    frpc.loading = false;
  }
}

async function pollFrpcInstallProgress() {
  const evtSource = new EventSource('/api/frpc/install/progress');
  await new Promise<void>((resolve) => {
    evtSource.onmessage = (e) => {
      try {
        const data = JSON.parse(e.data);
        frpcInstallProgress.state = data.state || 'idle';
        frpcInstallProgress.msg = data.msg || '';
        frpcInstallProgress.percent = data.percent ?? 0;
        frpcInstallProgress.stage = data.stage || '';
        if (['done', 'failed', 'canceled', 'idle'].includes(data.state)) {
          evtSource.close();
          resolve();
        }
      } catch { /* ignore */ }
    };
    evtSource.onerror = () => { evtSource.close(); resolve() };
    setTimeout(() => { evtSource.close(); resolve() }, 300000);
  });
}

async function uninstallFrpc() {
  try {
    await ElMessageBox.confirm(
      '确定要卸载 frpc 吗？配置文件将被保留。',
      '确认卸载',
      { confirmButtonText: '卸载', cancelButtonText: '取消', type: 'warning' }
    );
  } catch {
    return;
  }
  frpc.loading = true;
  try {
    const res = await axios.post('/api/frpc/install', { action: 'uninstall', mode: 'soft' });
    if (res.data.code === 0) {
      ElMessage.success(res.data.msg || '已卸载');
      await loadFrpcStatus();
    } else {
      ElMessage.error(res.data.msg || '卸载失败');
    }
  } catch (e: any) {
    ElMessage.error('请求失败: ' + (e.message ?? e));
  } finally {
    frpc.loading = false;
  }
}

async function checkFrpcRemoteVersion() {
  frpc.loading = true;
  try {
    const res = await axios.get('/api/frpc/remote-version');
    if (res.data.code === 0) {
      frpc.remoteVersion = res.data.data || '';
      if (frpc.remoteVersion) {
        ElMessage.success('最新版本: ' + frpc.remoteVersion);
      }
    } else {
      ElMessage.error(res.data.msg || '获取版本失败');
    }
  } catch (e: any) {
    ElMessage.error('请求失败: ' + (e.message ?? e));
  } finally {
    frpc.loading = false;
  }
}

// 切换到 Tailscale / SIM 切卡 / frpc tab 时自动刷新状态
watch(systemToolsActiveTab, (tab) => {
  if (tab === 'tailscale') {
    refreshTsStatus()
  } else if (tab === 'simswitch') {
    refreshSimStatus()
  } else if (tab === 'frpc') {
    loadFrpcStatus()
    loadFrpcProxies()
    loadFrpcConfig()
  }
})

async function mmControl(action: string) {
  stopMmControlStream()
  mmControlling.value = action
  mmControlOutput.value = '正在执行...\n'
  const params = new URLSearchParams({
    action,
    Authorization: localStorage.getItem('token') ?? '',
  })
  mmControlSource = new EventSource(`/api/mihomo/control/stream?${params.toString()}`)

  mmControlSource.addEventListener('line', (event: MessageEvent) => {
    const data = JSON.parse(event.data)
    mmControlOutput.value += `${data.line}\n`
    scrollMmControlOutputToBottom()
  })

  mmControlSource.addEventListener('done', async (event: MessageEvent) => {
    const data = JSON.parse(event.data)
    mmControlling.value = ''
    stopMmControlStream()
    mmControlOutput.value = mmControlOutput.value.trim()
    if (data.code === 0) {
      ElMessage.success(action + ' 成功')
    } else {
      ElMessage.error(data.msg ?? '执行失败')
      if (!mmControlOutput.value && data.output) {
        mmControlOutput.value = data.output
      } else if (data.msg && !mmControlOutput.value.includes(data.msg)) {
        mmControlOutput.value += `\n${data.msg}`
        scrollMmControlOutputToBottom()
      }
    }
    await loadMmStatus()
  })

  mmControlSource.onerror = async () => {
    stopMmControlStream()
    if (mmControlling.value) {
      ElMessage.error('实时日志连接中断')
      await loadMmStatus()
      mmControlling.value = ''
    }
  }
}

function stopMmControlStream() {
  if (mmControlSource) {
    mmControlSource.close()
    mmControlSource = null
  }
}

async function scrollMmControlOutputToBottom() {
  await nextTick()
  if (mmControlOutputEl.value) {
    mmControlOutputEl.value.scrollTop = mmControlOutputEl.value.scrollHeight
  }
}

async function checkMmVersion() {
  mmCheckingVersion.value = true
  try {
    const res = await axios.get('/api/mihomo/data/version')
    if (res.data.code === 0) {
      Object.assign(mmVersionInfo, res.data.data)
      mmVersionInfo.has_update
        ? ElMessage.warning('新版本：' + mmVersionInfo.remote_version)
        : ElMessage.success('已是最新版本')
    } else {
      ElMessage.error(res.data.msg)
    }
  } catch (e: any) {
    ElMessage.error('检查失败: ' + (e.message ?? e))
  } finally {
    mmCheckingVersion.value = false
  }
}

async function startMmUpdate() {
  try {
    const res = await axios.post('/api/mihomo/data/update')
    if (res.data.code === 0) {
      ElMessage.success('开始下载更新...')
      Object.assign(mmUpdateStatus, res.data.data)
      startMmUpdatePoll()
    } else {
      ElMessage.error(res.data.msg)
    }
  } catch (e: any) {
    ElMessage.error('启动更新失败: ' + (e.message ?? e))
  }
}

async function cancelMmUpdate() {
  try {
    const res = await axios.post('/api/mihomo/data/update/cancel')
    if (res.data.code === 0) ElMessage.info('已取消')
    else ElMessage.error(res.data.msg)
  } catch (e: any) {
    ElMessage.error(e.message ?? e)
  }
}

function startMmUpdatePoll() {
  if (mmUpdatePollTimer) return
  mmUpdatePollTimer = setInterval(async () => {
    try {
      const res = await axios.get('/api/mihomo/data/update/status')
      if (res.data.code !== 0) return
      Object.assign(mmUpdateStatus, res.data.data)
      if (mmUpdateStatus.state === 'done') {
        ElMessage.success('数据文件更新完成！')
        stopMmUpdatePoll()
        loadMmStatus()
      } else if (mmUpdateStatus.state === 'failed') {
        ElMessage.error('更新失败：' + mmUpdateStatus.msg)
        stopMmUpdatePoll()
      } else if (mmUpdateStatus.state === 'canceled') {
        stopMmUpdatePoll()
      }
    } catch { /* ignore */ }
  }, 1000)
}

function stopMmUpdatePoll() {
  if (mmUpdatePollTimer) { clearInterval(mmUpdatePollTimer); mmUpdatePollTimer = null }
}

// ── 配置文件 ──

async function loadMmConfig() {
  mmConfigLoading.value = true
  mmConfigError.value = ''
  try {
    const res = await axios.get('/api/mihomo/config')
    if (res.data.code === 0) {
      mmConfigText.value = res.data.data?.content ?? ''
    } else {
      mmConfigError.value = res.data.msg
    }
  } catch (e: any) {
    mmConfigError.value = '加载失败: ' + (e.message ?? e)
  } finally {
    mmConfigLoading.value = false
  }
}

async function saveMmConfig() {
  mmConfigSaving.value = true
  try {
    const res = await axios.put('/api/mihomo/config', { content: mmConfigText.value })
    if (res.data.code === 0) {
      ElMessage.success('配置已保存')
    } else {
      ElMessage.error(res.data.msg)
    }
  } catch (e: any) {
    ElMessage.error('保存失败: ' + (e.message ?? e))
  } finally {
    mmConfigSaving.value = false
  }
}

async function checkMmConfig() {
  mmConfigChecking.value = true
  mmConfigCheckOutput.value = ''
  try {
    const res = await axios.post('/api/mihomo/config/check')
    const output = (res.data.output ?? '').trim()
    if (res.data.code === 0) {
      ElMessage.success(res.data.msg || '配置有效')
      mmConfigCheckOutput.value = output || '配置校验通过。'
    } else {
      ElMessage.error(res.data.msg || '配置校验失败')
      mmConfigCheckOutput.value = output || (res.data.msg ?? '')
    }
  } catch (e: any) {
    ElMessage.error('请求失败: ' + (e.message ?? e))
  } finally {
    mmConfigChecking.value = false
  }
}

// ── 二进制安装 ──

async function checkMmBinaryVersion() {
  mmBinaryChecking.value = true
  try {
    const res = await axios.get('/api/mihomo/binary/version')
    if (res.data.code === 0) {
      Object.assign(mmBinaryVersionInfo, res.data.data)
      if (!mmBinaryVersionInfo.installed) {
        ElMessage.warning('Mihomo 内核未安装，可安装版本：' + (mmBinaryVersionInfo.remote_version || '未知'))
      } else if (mmBinaryVersionInfo.has_update) {
        ElMessage.warning('新版本可用：' + mmBinaryVersionInfo.remote_version)
      } else {
        ElMessage.success('已是最新版本')
      }
    } else {
      ElMessage.error(res.data.msg)
    }
  } catch (e: any) {
    ElMessage.error('检查失败: ' + (e.message ?? e))
  } finally {
    mmBinaryChecking.value = false
  }
}

async function startMmInstall() {
  try {
    const res = await axios.post('/api/mihomo/install')
    if (res.data.code === 0) {
      ElMessage.success('开始安装...')
      Object.assign(mmInstallStatus, res.data.data)
      startMmInstallPoll()
    } else {
      ElMessage.error(res.data.msg)
    }
  } catch (e: any) {
    ElMessage.error('启动安装失败: ' + (e.message ?? e))
  }
}

async function cancelMmInstall() {
  try {
    const res = await axios.post('/api/mihomo/install/cancel')
    if (res.data.code === 0) ElMessage.info('已取消')
    else ElMessage.error(res.data.msg)
  } catch (e: any) {
    ElMessage.error(e.message ?? e)
  }
}

function startMmInstallPoll() {
  if (mmInstallPollTimer) return
  mmInstallPollTimer = setInterval(async () => {
    try {
      const res = await axios.get('/api/mihomo/install/status')
      if (res.data.code !== 0) return
      Object.assign(mmInstallStatus, res.data.data)
      if (mmInstallStatus.state === 'done') {
        ElMessage.success('Mihomo 安装/更新完成！')
        stopMmInstallPoll()
        loadMmStatus()
      } else if (mmInstallStatus.state === 'failed') {
        ElMessage.error('安装失败：' + mmInstallStatus.msg)
        stopMmInstallPoll()
      } else if (mmInstallStatus.state === 'canceled') {
        stopMmInstallPoll()
      }
    } catch { /* ignore */ }
  }, 1000)
}

function stopMmInstallPoll() {
  if (mmInstallPollTimer) { clearInterval(mmInstallPollTimer); mmInstallPollTimer = null }
}

async function uninstallMm(mode: string) {
  const label = mode === 'full' ? '完全卸载' : '仅删除内核'
  try {
    await ElMessageBox.confirm(`确认执行：${label}？此操作不可逆。`, '卸载确认', {
      confirmButtonText: '确认卸载',
      cancelButtonText: '取消',
      type: 'warning',
    })
  } catch { return }
  mmUninstalling.value = mode
  try {
    const res = await axios.post('/api/mihomo/uninstall', { mode })
    if (res.data.code === 0) {
      ElMessage.success('卸载完成')
      await loadMmStatus()
    } else {
      ElMessage.error(res.data.msg)
    }
  } catch (e: any) {
    ElMessage.error('卸载失败: ' + (e.message ?? e))
  } finally {
    mmUninstalling.value = ''
  }
}

function stopMmAllPolls() {
  stopMmUpdatePoll()
  stopMmInstallPoll()
  stopMmControlStream()
}

function formatMmSize(bytes: number): string {
  if (bytes < 1024) return bytes + ' B'
  if (bytes < 1048576) return (bytes / 1024).toFixed(1) + ' KB'
  return (bytes / 1048576).toFixed(1) + ' MB'
}

// 短信转发
function smsForwardHandler() {
  ElNotification({
    title: '功能未实现',
    message: '短信转发功能尚未实现，敬请期待！',
    type: 'warning',
    duration: 5000,
  });
}

function netAmbrGetHandler() {
  axios.post('/api/net/ambr/get', { })
    .then((res) => {
      if (res.data.code !== 0) return;
      const data = res.data.data;
      netAmbr.value = {
        ...netAmbr.value,
        ...data,
        dl: { ...netAmbr.value.dl, ...data.dl },
        ul: { ...netAmbr.value.ul, ...data.ul },
      };
    })
}
function psmGetHandler() {
  axios.post('/api/wifi/psm/get', { ifaces: ['ra0', 'rai0', 'rai1'], })
    .then((res) => {
      if (res.data.code !== 0) return;
      const data = res.data.data;
      wifiInfo.value.ra0 = data.ra0_psm;
      wifiInfo.value.rai0 = data.rai0_psm;
      wifiInfo.value.rai1 = data.rai1_psm;

      // 2.4G: ra0
      wifiInfo.value.wifiStatus24 = data.ra0_status === 'up';
      // 5G: rai0
      wifiInfo.value.wifiStatus5 = data.rai0_status === 'up';
      wifiForm.wifi24_enabled = wifiInfo.value.wifiStatus24;
      wifiForm.wifi5_enabled = wifiInfo.value.wifiStatus5;

      // psm
      wifiInfo.value.highPerformance = data.rai0_psm === 'off';
      wifiForm.high_performance = wifiInfo.value.highPerformance;
    })
}
async function psmSetHandler(val:boolean, showMessage: boolean = true){
  if (wifiPsmSaving.value) return;
  wifiPsmSaving.value = true;
  wifiSettingsSaving.value = 'psm';
  try {
    const res = await axios.post('/api/wifi/psm/set', {
      ifaces: ['ra0', 'rai0', 'rai1'],
      mode: val ? 'off' : 'on',
    });
    if (res.data.code !== 0) throw new Error(res.data.msg || 'WiFi 性能模式切换失败');
    psmGetHandler();
    if (showMessage) ElMessage.success('WiFi已切换为:' + (val ? '高性能模式' : '省电模式'));
  } catch (err: any) {
    ElMessage.error(err.message || 'WiFi 性能模式切换失败');
  } finally {
    wifiPsmSaving.value = false;
    wifiSettingsSaving.value = '';
  }
}
function wifiStateSetHandler(iface:string, val:boolean){
  axios.post('/api/wifi/state/set', {
    ifaces: [iface],
    up: val,
  }).then((res) => {
    psmGetHandler()
    if (iface === 'ra0') wifiForm.wifi24_enabled = val;
    if (iface === 'rai0') wifiForm.wifi5_enabled = val;
    ElMessage.success((iface == 'ra0' ? '2.4G' : ((iface == 'rai0' ? '5G' : '其他'))) + '-WiFi已' + (val ? '开启' : '关闭'));
  });
}
function clampPercent(value: number) {
  if (Number.isNaN(value)) return 0;
  return Math.max(0, Math.min(100, value));
}

const totalCpuLoad = computed(() => {
  const idle = Number(deviceInfo.value.cpuinfo?.[0]?.idle ?? 100);
  return clampPercent(100 - idle);
});

// 根据电量百分比给电池图标分配颜色等级
const batteryStateClass = computed(() => {
  const p = Number(deviceInfo.value?.bat_percent ?? NaN);
  if (!Number.isFinite(p)) return '';
  if (p <= 20) return 'low';
  if (p <= 50) return 'medium';
  return '';
});

const cpuCoreLoads = computed(() => {
  return [1, 2, 3, 4].map((index) => {
    const idle = Number(deviceInfo.value.cpuinfo?.[index]?.idle ?? 100);
    return {
      name: `核心${index}`,
      value: clampPercent(100 - idle),
    };
  });
});

const cpuPieStyle = computed(() => {
  const load = totalCpuLoad.value;
  return {
    background: `conic-gradient(
      #63e6be 0% ${load}%,
      rgba(255,255,255,0.12) ${load}% 100%
    )`,
  };
});

function getTempPercent(temp: unknown): number {
  const n = Number(temp);
  if (Number.isNaN(n)) return 0;

  // 假设 0~100℃ 映射成 0~100%
  return Math.max(0, Math.min(100, n));
}

function getTempClass(temp: unknown): string {
  const n = Number(temp);
  if (Number.isNaN(n)) return 'normal';

  if (n >= 70) return 'danger';
  if (n >= 55) return 'warning';
  return 'normal';
}

function getTempText(temp: unknown): string {
  const n = Number(temp);
  if (Number.isNaN(n)) return '-';

  if (n >= 70) return '过热';
  if (n >= 55) return '偏高';
  return '正常';
}

// ─────────────────────────── 已连接设备列表（无线 + 有线） ───────────────────────────

interface ConnectedDevice {
  ip_address: string;
  mac_address: string;
  hostname: string;
  interface_type: string;
  access_time: string;
  // 以下字段由 iwinfo assoclist 按 MAC 匹配补充（仅无线终端）
  signal?: number;   // 信号强度，dBm
  tx_rate?: number;  // 设备下行协商速率（AP 发送给终端），kbit/s
}

const deviceDialogVisible = ref(false);
const deviceListLoading = ref(false);
const wirelessDeviceList = ref<ConnectedDevice[]>([]);
const wiredDeviceList = ref<ConnectedDevice[]>([]);

function getDeviceTagClass(interfaceType: string): string {
  if (interfaceType === '5G') return 'tag-5g';
  if (interfaceType === 'Ethernet') return 'tag-ethernet';
  return 'tag-24g';
}

// 协商速率：iwinfo 的 rate 单位为 kbit/s，转成 Mbps 整数展示（单位在模板里统一加）
function formatRate(mbps?: number): string {
  if (!mbps || mbps <= 0) return '-';
  return String(Math.round(mbps));
}

// 信号强度分级配色：数值越接近 0 越强
function signalClass(signal?: number): string {
  if (signal == null) return '';
  if (signal >= -50) return 'signal-strong';
  if (signal >= -60) return 'signal-good';
  if (signal >= -70) return 'signal-fair';
  return 'signal-weak';
}

// 归一化 MAC：去分隔符 + 大写，兼容 ZTE 列表与 iwinfo 之间冒号/横线/大小写差异
const normMac = (m: any) => String(m || '').toUpperCase().replace(/[^0-9A-F]/g, '');

// 从 /api/wifi/clients 返回的 hostapd 原始数据中，按 MAC 建立 信号 + 协商速率 索引
// API 返回格式: { code: 0, data: { ra0: { clients: {MAC: {signal, rate: {tx, rx}}} }, rai0: {...}, rai1: {...} } }
// hostapd 的 rate.tx / rate.rx 单位是 1 Mbps（如 72 表示 72 Mbps），直接显示即可
function buildRfMapFromApiResponse(apiData: Record<string, any>): Record<string, { signal: number; txRate: number }> {
  const rfMap: Record<string, { signal: number; txRate: number }> = {};
  for (const iface of ['ra0', 'rai0', 'rai1']) {
    const clients = apiData[iface]?.clients;
    if (!clients || typeof clients !== 'object') continue;
    for (const [mac, st] of Object.entries(clients)) {
      const key = normMac(mac);
      if (!key) continue;
      const stAny = st as any;
      rfMap[key] = {
        signal: stAny.signal,
        txRate: stAny.rate?.tx ?? 0,  // hostapd rate 单位已经是 Mbps
      };
    }
  }
  return rfMap;
}

// 通过 /api/wifi/clients 获取无线客户端信号和速率
async function fetchWirelessRfMap(): Promise<Record<string, { signal: number; txRate: number }>> {
  try {
    const res = await axios.get('/api/wifi/clients?t=' + Date.now());
    if (res.data?.code === 0 && res.data?.data) {
      return buildRfMapFromApiResponse(res.data.data);
    }
  } catch (e) {
    console.error('[fetchWirelessRfMap] API call failed:', e);
  }
  return {};
}

// 把信号/下行速率原地更新到现有无线设备（按 MAC 或 up_mac_address）；匹配不到则清空那两行
// MLO 设备可能使用不同的 MAC 地址（mac_address vs up_mac_address）
function applyRfToWireless(rfMap: Record<string, { signal: number; txRate: number }>) {
  for (const d of wirelessDeviceList.value) {
    // 尝试匹配 mac_address 或 up_mac_address（MLO 设备可能使用 up_mac_address）
    const rf = rfMap[normMac(d.mac_address)] || rfMap[normMac(d.up_mac_address)];
    d.signal = rf ? rf.signal : undefined;
    d.tx_rate = rf ? rf.txRate : undefined;
  }
}

// 弹窗期间每秒刷新 信号 + 协商速率。用自调度 setTimeout（等上次完成再排下次），
// 避免慢网络下请求叠加；关闭弹窗或组件卸载时停止。
let deviceRfTimer: number | null = null;
function startDeviceRfRefresh() {
  stopDeviceRfRefresh();
  const tick = async () => {
    if (!deviceDialogVisible.value) return;
    try {
      const rfMap = await fetchWirelessRfMap();
      if (!deviceDialogVisible.value) return; // 等待期间被关掉
      applyRfToWireless(rfMap);
    } catch { /* 刷新失败静默，不打断弹窗 */ }
    if (deviceDialogVisible.value) {
      deviceRfTimer = window.setTimeout(tick, 1000);
    }
  };
  deviceRfTimer = window.setTimeout(tick, 1000);
}
function stopDeviceRfRefresh() {
  if (deviceRfTimer != null) {
    clearTimeout(deviceRfTimer);
    deviceRfTimer = null;
  }
}

async function openDeviceDialog() {
  deviceDialogVisible.value = true;
  deviceListLoading.value = true;
  wirelessDeviceList.value = [];
  wiredDeviceList.value = [];
  try {
    const resultMap = await callUbusBatch([
      {
        jsonrpc: '2.0',
        id: 98,
        method: 'call',
        params: [
          SESSION_ID,
          'zwrt_router.api',
          'router_wireless_access_list',
          { start_id: 1, end_id: 64 },
        ],
      },
      {
        jsonrpc: '2.0',
        id: 99,
        method: 'call',
        params: [
          SESSION_ID,
          'zwrt_router.api',
          'router_lan_access_list',
          {},
        ],
      },
    ]);

    // 通过 /api/wifi/clients 获取无线客户端信号和速率
    let rfMap: Record<string, { signal: number; txRate: number }> = {};
    try {
      const rfRes = await axios.get('/api/wifi/clients?t=' + Date.now());
      if (rfRes.data?.code === 0 && rfRes.data?.data) {
        rfMap = buildRfMapFromApiResponse(rfRes.data.data);
      }
    } catch (e) {
      console.error('[openDeviceDialog] wifi/clients failed:', e);
    }

    if (resultMap[98]?.wireless_access_list_info) {
      wirelessDeviceList.value = (resultMap[98].wireless_access_list_info as ConnectedDevice[]).map((d) => {
        const rf = rfMap[normMac(d.mac_address)] || rfMap[normMac(d.up_mac_address)];
        return rf ? { ...d, signal: rf.signal, tx_rate: rf.txRate } : d;
      });
    }
    if (resultMap[99]?.lan_access_list_info) {
      wiredDeviceList.value = resultMap[99].lan_access_list_info;
    }
  } catch (e: any) {
    ElMessage.error('获取设备列表失败: ' + (e?.message ?? e));
  } finally {
    deviceListLoading.value = false;
  }
  // 弹窗期间每秒刷新 信号 + 协商速率（有无线设备才轮询）
  if (deviceDialogVisible.value && wirelessDeviceList.value.length > 0) {
    startDeviceRfRefresh();
  }
}

// 弹窗打开时锁住底层页面滚动。index.html 把 html/body/#app 都设为 height:100%,
// 整页滚动发生在 html/window 上。若直接给 html 设 overflow:hidden,浏览器会把滚动位置
// 强制归零（整页跳到顶部），且关闭后无法恢复——这正是“点开弹窗页面跳回顶部”的根因。
// 改用「固定 body + 记录/还原 scrollY」：锁定时把 body 设为 position:fixed 并上移 scrollY,
// 既挡住背景滚动又保留视觉位置；关闭时还原样式并 scrollTo 回原位。
let lockedScrollY = 0;
watch([deviceDialogVisible, mmDialogVisible, networkSettingsDialogVisible, wifiSettingsDialogVisible, systemToolsDialogVisible], ([deviceOpen, mmOpen, networkOpen, wifiOpen, toolsOpen]) => {
  const anyOpen = deviceOpen || mmOpen || networkOpen || wifiOpen || toolsOpen;
  const body = document.body;
  if (anyOpen) {
    lockedScrollY = window.scrollY || document.documentElement.scrollTop || 0;
    body.style.position = 'fixed';
    body.style.top = `-${lockedScrollY}px`;
    body.style.left = '0';
    body.style.right = '0';
    body.style.width = '100%';
    body.style.height = 'auto'; // 覆盖 index.html 的 height:100%，否则 fixed 后超出一屏的内容会被裁掉
    body.style.overflow = 'hidden';
  } else {
    body.style.position = '';
    body.style.top = '';
    body.style.left = '';
    body.style.right = '';
    body.style.width = '';
    body.style.height = '';
    body.style.overflow = '';
    window.scrollTo(0, lockedScrollY);
  }
});

// 关闭「已连接设备」弹窗时停止每秒刷新（按钮 / 点遮罩 / ESC 都会触发）
watch(deviceDialogVisible, (open) => {
  if (!open) stopDeviceRfRefresh();
});

watch(mmDialogVisible, (open) => {
  if (!open) stopMmControlStream();
});

watch(systemToolsActiveTab, (tab) => {
  if (!systemToolsDialogVisible.value) return;
  if (tab === 'sms') {
    loadSmsForwardStatus();
    if (smsMessages.value.length === 0) loadSmsMessages();
  }
  if (tab === 'rcLocal' && !rcLocal.loaded) loadRcLocal();
  if (tab === 'hosts' && !hosts.loaded) loadHosts();
  if (tab === 'cell' && !cellLookup.dataLoaded && !cellLookup.loading) loadCellLookupData();
});

watch(mmEntryUnlocked, syncMmConnectivity);

onMounted(() => {
  document.addEventListener('visibilitychange', syncMmConnectivity);
  initMmEntryState();
  loadSmsForwardStatus();
  fetchAllData();
  loadDeviceSettings();
  startTrafficDailyRefresh();
  if (autoRefresh.value) {
    startAutoRefresh();
  }
  // 获取WiFi状态
  psmGetHandler();
  // 获取签约速率
  netAmbrGetHandler();
  // G5Pro: 直接加载 Mihomo 状态（彩蛋已解锁）
  loadMmStatus();
});

onUnmounted(() => {
  document.removeEventListener('visibilitychange', syncMmConnectivity);
  stopMmConnectivity();
  stopAutoRefresh();
  stopTrafficDailyRefresh();
  stopMmAllPolls();
  stopLocalSpeedTest();
  stopDeviceRfRefresh();
  if (simCdTimer) clearInterval(simCdTimer);
  if (mmGateClickTimer) {
    clearTimeout(mmGateClickTimer);
    mmGateClickTimer = null;
  }
  // 兜底还原（防止组件卸载时仍残留锁定样式）
  const body = document.body;
  body.style.position = '';
  body.style.top = '';
  body.style.left = '';
  body.style.right = '';
  body.style.width = '';
  body.style.height = '';
  body.style.overflow = '';
});
</script>

<style scoped>
.mm-action-button { position: relative; }
.mm-connectivity-dot {
  position: absolute;
  top: 8px;
  right: 8px;
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: #94a3b8;
  box-shadow: 0 0 0 2px rgba(15, 23, 42, 0.65);
}
.mm-connectivity-dot.online { background: #22c55e; }
.mm-connectivity-dot.offline { background: #ef4444; }

/* 基础样式 */
.page {
  color: white;
  min-height: 100vh;
  background: linear-gradient(135deg, #1e3c72 0%, #2a5298 50%, #3b82f6 100%);
  padding: 20px;
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
}

/* 页面头部 */
.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  backdrop-filter: blur(20px);
  border-radius: 16px;
  padding: 12px 16px;
  margin-bottom: 24px;
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.2);
  border: 1px solid rgba(255, 255, 255, 0.3);
}


.title-section {
  display: flex;
  align-items: center;
  gap: 16px;
}

.title {
  font-size: 28px;
  font-weight: 700;
  color: #ffffff;
  margin: 0;
}

.status-indicator {
  display: flex;
  align-items: center;
  gap: 8px;
}

.status-dot {
  width: 12px;
  height: 12px;
  border-radius: 50%;
  animation: pulse 2s infinite;
}

.status-dot.online {
  background: #48bb78;
}

.status-dot.pending {
  background: #f6ad55;
}

.status-dot.offline {
  background: #e53e3e;
}

.status-text {
  font-size: 14px;
  font-weight: 500;
  color: rgba(255, 255, 255, 0.8);
}

@keyframes pulse {
  0%,
  100% {
    opacity: 1;
  }
  50% {
    opacity: 0.5;
  }
}

/* 控制区域 */
.controls {
  display: flex;
  align-items: center;
  gap: 16px;
}

.top-status-controls {
  display: flex;
  align-items: center;
  gap: 10px;
}

.quick-actions-grid {
  display: grid;
  grid-auto-flow: column;
  grid-auto-columns: minmax(132px, max-content);
  align-items: center;
  justify-content: center;
  gap: 10px;
}

.quick-action-button,
.wifi-mode-button {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  min-height: 42px;
  width: 100%;
  max-width: 100%;
  box-sizing: border-box;
  padding: 6px 10px 6px 10px;
  border: 1px solid rgba(125, 211, 252, 0.35);
  border-radius: 8px;
  color: rgba(255, 255, 255, 0.92);
  background: rgba(14, 165, 233, 0.18);
  box-shadow: 0 6px 18px rgba(14, 116, 144, 0.18);
  cursor: pointer;
  transition: transform 0.2s ease, border-color 0.2s ease, background 0.2s ease, box-shadow 0.2s ease;
}

.quick-action-button.active {
  border-color: rgba(74, 222, 128, 0.45);
  background: linear-gradient(135deg, rgba(34, 197, 94, 0.26), rgba(14, 165, 233, 0.18));
  box-shadow: 0 6px 18px rgba(34, 197, 94, 0.18);
}

.adb-action-button.active {
  border-color: rgba(96, 165, 250, 0.5);
  background: linear-gradient(135deg, rgba(37, 99, 235, 0.28), rgba(14, 165, 233, 0.2));
  box-shadow: 0 6px 18px rgba(37, 99, 235, 0.2);
}

.mm-action-button.active {
  border-color: rgba(167, 139, 250, 0.5);
  background: linear-gradient(135deg, rgba(124, 58, 237, 0.28), rgba(14, 165, 233, 0.2));
  box-shadow: 0 6px 18px rgba(124, 58, 237, 0.2);
}

.speedtest-action-button.active {
  border-color: rgba(45, 212, 191, 0.52);
  background: linear-gradient(135deg, rgba(20, 184, 166, 0.28), rgba(14, 165, 233, 0.2));
  box-shadow: 0 6px 18px rgba(20, 184, 166, 0.2);
}

/* Mihomo 弹窗样式见文件底部非 scoped 块（因 el-dialog teleport 到 body） */

/* ============ 数据模式 Select 触发器 - 玻璃风格 ============ */
.net-select {
  width: 78px;
  margin-top: 3px; /* 与上方 title 留间距，对齐其他 quick-action 副标题的视觉节奏 */
}
.net-select :deep(.el-select__wrapper) {
  min-height: 20px;
  height: 20px;
  width: 78px;
  padding: 0 6px;
  font-size: 11px;
  background: rgba(255, 255, 255, 0.15);
  border: 1px solid rgba(255, 255, 255, 0.3);
  border-radius: 6px;
  box-shadow: none;
  transition: background 0.2s ease, border-color 0.2s ease;
}
.net-select :deep(.el-select__wrapper.is-hovering),
.net-select :deep(.el-select__wrapper.is-focused) {
  background: rgba(255, 255, 255, 0.22);
  border-color: rgba(255, 255, 255, 0.55);
  box-shadow: none;
}
.net-select :deep(.el-select__selected-item) {
  color: #ffffff;
  font-weight: 600;
}
.net-select :deep(.el-select__placeholder) {
  color: rgba(255, 255, 255, 0.55);
}
.net-select :deep(.el-select__caret),
.net-select :deep(.el-icon) {
  color: rgba(255, 255, 255, 0.75);
}
/* iOS Safari/Chrome 在聚焦字号 < 16px 的表单控件时会自动放大页面，且选完不会自动缩回。
   el-select 真正聚焦的是内部隐藏 <input>，把它字号提到 16px 即可阻止放大；
   可见文字渲染在 .el-select__selected-item 上，仍保持 11px，外观不变。 */
.net-select :deep(.el-select__input) {
  font-size: 16px;
}


.wifi-mode-button.active {
  border-color: rgba(251, 191, 36, 0.48);
  background: linear-gradient(135deg, rgba(245, 158, 11, 0.28), rgba(14, 165, 233, 0.2));
  box-shadow: 0 6px 18px rgba(245, 158, 11, 0.2);
}

.quick-action-button:hover:not(:disabled),
.wifi-mode-button:hover:not(:disabled) {
  transform: translateY(-2px);
  border-color: rgba(255, 255, 255, 0.55);
  box-shadow: 0 10px 22px rgba(15, 23, 42, 0.24);
}

.quick-action-button:disabled,
.wifi-mode-button:disabled {
  cursor: not-allowed;
  opacity: 0.72;
}

.quick-action-button:focus-visible,
.wifi-mode-button:focus-visible {
  outline: 2px solid rgba(255, 255, 255, 0.5);
  outline-offset: 2px;
}

.wifi-mode-button.saving .wifi-mode-icon {
  animation: pulse 1s ease-in-out infinite;
}

.quick-action-icon,
.wifi-mode-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: 0 0 auto;
  width: 30px;
  height: 30px;
  border-radius: 8px;
  font-size: 11px;
  font-weight: 800;
  color: #0f172a;
  background: rgba(255, 255, 255, 0.9);
}

.quick-action-copy,
.wifi-mode-copy {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  min-width: 0;
  line-height: 1.15;
}

.quick-action-title,
.wifi-mode-title {
  font-size: 13px;
  font-weight: 700;
  white-space: nowrap;
}

.quick-action-subtitle,
.wifi-mode-action {
  margin-top: 3px;
  font-size: 11px;
  font-weight: 600;
  color: rgba(255, 255, 255, 0.72);
  white-space: nowrap;
}

.checkbox-label {
  display: flex;
  align-items: center;
  gap: 4px;
  cursor: pointer;
  font-size: 14px;
  font-weight: 500;
  color: rgba(255, 255, 255, 0.9);
}

.checkbox-label input[type='checkbox'] {
  display: none;
}

.checkmark {
  width: 14px;
  height: 14px;
  border: 2px solid rgba(255, 255, 255, 0.6);
  border-radius: 4px;
  position: relative;
  transition: all 0.2s ease;
}

.checkbox-label input[type='checkbox']:checked + .checkmark {
  background: #4299e1;
  border-color: #4299e1;
}

.checkbox-label input[type='checkbox']:checked + .checkmark::after {
  content: '✓';
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  color: white;
  font-size: 12px;
  font-weight: bold;
}

.auto-refresh-controls select {
  padding: 4px 6px;
  border: 2px solid rgba(255, 255, 255, 0.3);
  border-radius: 8px;
  background: rgba(255, 255, 255, 0.15);
  backdrop-filter: blur(10px);
  font-size: 14px;
  color: rgba(255, 255, 255, 0.9);
  cursor: pointer;
  transition: border-color 0.2s ease;
}

.auto-refresh-controls select:focus {
  outline: none;
  border-color: #4299e1;
}

.auto-refresh-controls select:disabled {
  background: rgba(255, 255, 255, 0.05);
  color: rgba(255, 255, 255, 0.4);
  cursor: not-allowed;
}

/* 按钮样式 */
.btn {
  padding: 5px 10px;
  border: none;
  border-radius: 8px;
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.2s ease;
  display: flex;
  align-items: center;
  gap: 8px;
}

.btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.btn-primary {
  background: #409eff5d;
  color: white;
  box-shadow: 0 4px 12px rgba(66, 153, 225, 0.1);
}

.btn-primary:hover:not(:disabled) {
  transform: translateY(-2px);
  box-shadow: 0 6px 16px rgba(66, 153, 225, 0.4);
}

.btn-danger {
  background: linear-gradient(135deg, #e53e3e, #c53030);
  color: white;
  box-shadow: 0 4px 12px rgba(229, 62, 62, 0.3);
}

.btn-danger:hover:not(:disabled) {
  transform: translateY(-2px);
  box-shadow: 0 6px 16px rgba(229, 62, 62, 0.4);
}

.spinner {
  width: 16px;
  height: 16px;
  border: 2px solid transparent;
  border-top: 2px solid currentColor;
  border-radius: 50%;
  animation: spin 1s linear infinite;
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

/* 状态页面 */
.loading,
.error,
.empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 400px;
  background: rgba(255, 255, 255, 0.15);
  backdrop-filter: blur(20px);
  border-radius: 16px;
  padding: 40px;
  text-align: center;
  border: 1px solid rgba(255, 255, 255, 0.3);
}

.loading-spinner {
  width: 48px;
  height: 48px;
  border: 4px solid #e2e8f0;
  border-top: 4px solid #4299e1;
  border-radius: 50%;
  animation: spin 1s linear infinite;
  margin-bottom: 20px;
}

.error-icon {
  font-size: 48px;
  margin-bottom: 16px;
}

.empty-icon {
  font-size: 64px;
  margin-bottom: 20px;
}

.loading p,
.error h3,
.error p,
.empty h3,
.empty p {
  color: rgba(255, 255, 255, 0.9);
  margin: 0;
}

.error h3,
.empty h3 {
  font-size: 24px;
  font-weight: 600;
  margin-bottom: 8px;
}

/* 内容区域 - 等宽网格 */
.content {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(380px, 1fr));
  justify-content: center;
  gap: 24px;
  align-items: stretch; /* 卡片等高 */
}

/* 卡片样式 */
.card {
  backdrop-filter: blur(20px);
  border-radius: 16px;
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.2);
  border: 1px solid rgba(255, 255, 255, 0.3);
  overflow: hidden;
  transition: transform 0.2s ease, box-shadow 0.2s ease;
  display: flex;
  flex-direction: column;
}

.card:hover {
  transform: translateY(-4px);
  box-shadow: 0 12px 40px rgba(0, 0, 0, 0.15);
}

.hd {
  display: flex;
  gap: 10px;
}
.hd img {
  width: 24px;
}

.card-header {
  background: rgba(255, 255, 255, 0.1);
  padding: 12px 16px;
  border-bottom: 1px solid rgba(255, 255, 255, 0.2);
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.card-header h3 {
  font-size: 18px;
  font-weight: 600;
  color: #ffffff;
  margin: 0;
}

.card-tags {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 8px;
  flex-wrap: wrap;
}

.card-content {
  padding: 16px;
  display: flex;
  flex: 1 1 auto;
  flex-direction: column;
}

/* 设备信息卡片 */
.device-info-card {
  grid-column: 1 / -1; /* 占据整行 */
}

/* 操作卡片 */
.device-actions-card {
  grid-column: 1 / -1; /* 占据整行 */
}

.device-stats {
  display: grid;
  grid-template-columns: 1fr 1fr 1fr;
  gap: 24px;
  align-items: stretch;
}

.device-item {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.health-card {
  position: relative;          /* 相对定位，避免被父元素限制 */
  z-index: 1;                  /* 确保浮动在上层显示 */
  transition: transform 0.2s ease, box-shadow 0.2s ease;
}

.health-card:hover {
  transform: translateY(-3px);
  box-shadow: 0 6px 12px rgba(0,0,0,0.15);
}

.device-label {
  font-size: 12px;
  font-weight: 600;
  color: rgba(255, 255, 255, 0.7);
  text-transform: uppercase;
  letter-spacing: 0.5px;
}

.device-values {
  display: flex;
  gap: 16px;
}

.load-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
}

.load-label {
  font-size: 10px;
  color: rgba(255, 255, 255, 0.6);
}

.load-value {
  font-size: 16px;
  font-weight: 700;
  color: rgba(255, 255, 255, 0.9);
}

.memory-info {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.memory-bar {
  position: relative;
  height: 20px;
  background: rgba(255, 255, 255, 0.1);
  border-radius: 10px;
  overflow: hidden;
  border: 1px solid rgba(255, 255, 255, 0.2);
}

.memory-fill {
  height: 100%;
  background: linear-gradient(
    90deg,
    #62718abb 0%,
    #68d391bb 70%,
    #63b3edbb 100%
  );
  border-radius: 10px;
  transition: width 0.3s ease;
}

.memory-text {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  font-size: 11px;
  font-weight: 600;
  color: #ffffff;
  text-shadow: 0 1px 2px rgba(0, 0, 0, 0.5);
}

.memory-details {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 16px;
  color: rgba(255, 255, 255, 0.8);
}

.memory-used {
  font-weight: 600;
}

.memory-separator {
  color: rgba(255, 255, 255, 0.5);
}

.memory-total {
  color: rgba(255, 255, 255, 0.7);
}

.temp-info {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.temp-value {
  font-size: 18px;
  font-weight: 700;
  color: rgba(255, 255, 255, 0.9);
}

.temp-bar {
  height: 16px;
  background: rgba(255, 255, 255, 0.1);
  border-radius: 8px;
  overflow: hidden;
  border: 1px solid rgba(255, 255, 255, 0.2);
}

.temp-fill {
  height: 100%;
  background: linear-gradient(
    90deg,
    #62718abb 0%,
    #68d391bb 70%,
    #63b3edbb 100%
  );
  border-radius: 8px;
  transition: width 0.3s ease;
}

.uptime-value {
  font-size: 20px;
  font-weight: 600;
  line-height: 1.25;
  color: rgba(255, 255, 255, 0.9);
  white-space: nowrap;
}

/* 信息网格 */
/* 信息网格：默认双列 */
.info-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.info-item {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
}

.info-item .label {
  font-size: 12px;
  font-weight: 600;
  color: rgba(255, 255, 255, 0.7);
  text-transform: uppercase;
  letter-spacing: 0.5px;
}

.info-item .value {
  font-size: 14px;
  font-weight: 500;
  color: rgba(255, 255, 255, 0.9);
  word-break: break-all;
  overflow-wrap: anywhere;
  white-space: normal;
}

.info-item {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.info-item .label {
  font-size: 12px;
  font-weight: 600;
  color: rgba(255, 255, 255, 0.7);
  text-transform: uppercase;
  letter-spacing: 0.5px;
}

.info-item .value {
  font-size: 14px;
  font-weight: 500;
  color: rgba(255, 255, 255, 0.9);
  word-break: break-all;
  white-space: pre-wrap;
  word-wrap: break-word;
}

/* 标签样式 */
.tag {
  display: inline-block;
  padding: 4px 8px;
  border-radius: 6px;
  font-size: 12px;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.5px;
}

/* 连接状态 tag 含 IPv4/IPv6 等大小写敏感的写法，关掉统一大写以免显示成 IPV4 */
.tag.conn-status {
  text-transform: none;
}

.tag.success {
  background: rgba(54, 237, 69, 0.2);
  color: #75f655;
  border: 1px solid rgba(54, 237, 69, 0.3);
}

.tag.warning {
  background: rgba(237, 137, 54, 0.2);
  color: #f6ad55;
  border: 1px solid rgba(237, 137, 54, 0.3);
}

.tag.danger {
  background: rgba(229, 62, 62, 0.2);
  color: #fc8181;
  border: 1px solid rgba(229, 62, 62, 0.3);
}

.tag.excellent {
  background: rgba(72, 187, 120, 0.22);
  color: #7ee787;
  border: 1px solid rgba(72, 187, 120, 0.35);
}

.tag.good {
  background: rgba(56, 189, 248, 0.18);
  color: #7dd3fc;
  border: 1px solid rgba(56, 189, 248, 0.34);
}

.tag.fair {
  background: rgba(237, 137, 54, 0.2);
  color: #f6ad55;
  border: 1px solid rgba(237, 137, 54, 0.3);
}

.tag.poor {
  background: rgba(229, 62, 62, 0.2);
  color: #fc8181;
  border: 1px solid rgba(229, 62, 62, 0.3);
}

.tag.unknown {
  background: rgba(148, 163, 184, 0.16);
  color: #cbd5e1;
  border: 1px solid rgba(148, 163, 184, 0.26);
}

/* 信号进度条 */
.signal-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(140px, 1fr));
  gap: 16px;
}

.signal-item {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.signal-label-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  min-width: 0;
}

.signal-label-help {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  min-width: 0;
}

.signal-help-trigger {
  width: 18px;
  height: 18px;
  padding: 0;
  border: 1px solid rgba(125, 211, 252, 0.45);
  border-radius: 50%;
  background: rgba(56, 189, 248, 0.12);
  color: #7dd3fc;
  cursor: pointer;
  font-size: 13px;
  font-weight: 800;
  line-height: 18px;
  text-align: center;
  transition: background 0.2s ease, border-color 0.2s ease, color 0.2s ease;
}

.signal-help-trigger:hover,
.signal-help-trigger[aria-expanded='true'] {
  background: rgba(56, 189, 248, 0.24);
  border-color: rgba(125, 211, 252, 0.7);
  color: #dff6ff;
}

.signal-help-panel {
  padding: 10px 12px;
  border: 1px solid rgba(148, 163, 184, 0.22);
  border-radius: 8px;
  background: rgba(15, 23, 42, 0.72);
  color: rgba(255, 255, 255, 0.82);
  font-size: 12px;
  line-height: 1.55;
}

.signal-help-title {
  color: #ffffff;
  font-size: 13px;
  font-weight: 700;
}

.signal-help-desc {
  margin-top: 4px;
}

.signal-help-ranges {
  display: grid;
  gap: 4px;
  margin-top: 8px;
}

.signal-help-ranges div {
  display: flex;
  align-items: center;
  gap: 6px;
}

.signal-help-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  flex: 0 0 auto;
}

.signal-help-dot.excellent {
  background: #68d391;
}

.signal-help-dot.good {
  background: #38bdf8;
}

.signal-help-dot.fair {
  background: #f6ad55;
}

.signal-help-dot.poor {
  background: #fc8181;
}

.signal-status {
  flex: 0 0 auto;
  min-width: 38px;
  padding: 2px 7px;
  border-radius: 999px;
  font-size: 11px;
  font-weight: 700;
  line-height: 1.35;
  text-align: center;
  white-space: nowrap;
}

.signal-status.excellent {
  background: rgba(72, 187, 120, 0.18);
  color: #7ee787;
}

.signal-status.good {
  background: rgba(56, 189, 248, 0.16);
  color: #7dd3fc;
}

.signal-status.fair {
  background: rgba(237, 137, 54, 0.18);
  color: #f6ad55;
}

.signal-status.poor {
  background: rgba(229, 62, 62, 0.18);
  color: #fc8181;
}

.signal-status.unknown {
  background: rgba(148, 163, 184, 0.14);
  color: #cbd5e1;
}

.signal-value {
  font-weight: 800;
  transition: color 0.2s ease, text-shadow 0.2s ease;
}

.signal-value.excellent {
  color: #7ee787;
  text-shadow: 0 0 10px rgba(126, 231, 135, 0.26);
}

.signal-value.good {
  color: #7dd3fc;
  text-shadow: 0 0 10px rgba(125, 211, 252, 0.22);
}

.signal-value.fair {
  color: #f6ad55;
  text-shadow: 0 0 10px rgba(246, 173, 85, 0.22);
}

.signal-value.poor {
  color: #fc8181;
  text-shadow: 0 0 10px rgba(252, 129, 129, 0.24);
}

.signal-value.unknown {
  color: #cbd5e1;
  text-shadow: none;
}

.progress-bar {
  position: relative;
  height: 24px;
  background: rgba(255, 255, 255, 0.1);
  border-radius: 12px;
  overflow: hidden;
  border: 1px solid rgba(255, 255, 255, 0.2);
}

.progress-fill {
  height: 100%;
  background: linear-gradient(90deg, #64748bbb 0%, #38bdf8bb 100%);
  border-radius: 12px;
  transition: width 0.3s ease;
  position: relative;
}

.progress-fill.excellent {
  background: linear-gradient(90deg, #2f855abb 0%, #68d391dd 100%);
}

.progress-fill.good {
  background: linear-gradient(90deg, #0f766ebb 0%, #38bdf8dd 100%);
}

.progress-fill.fair {
  background: linear-gradient(90deg, #8a5a1fbb 0%, #f6ad55dd 100%);
}

.progress-fill.poor {
  background: linear-gradient(90deg, #7f1d1dbb 0%, #fc8181dd 100%);
}

.progress-fill.unknown {
  background: linear-gradient(90deg, #475569bb 0%, #94a3b8bb 100%);
}

.progress-text {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  font-size: 12px;
  font-weight: 600;
  color: #ffffff;
  text-shadow: 0 1px 2px rgba(0, 0, 0, 0.5);
  z-index: 1;
}

/* 顶部网络信息卡片中的信号条图标 */
.signal-bars {
  display: inline-flex;
  align-items: flex-end;
  gap: 3px;
}

.bar {
  width: 5px;
  height: 6px;
  background: rgba(255, 255, 255, 0.16);
  border-radius: 2.5px 2.5px 1px 1px; /* 顶部更圆，更像信号图标 */
  box-shadow: inset 0 0 0 1px rgba(255, 255, 255, 0.05);
  transition: height 0.2s ease, background 0.25s ease, box-shadow 0.25s ease;
}

.full-bar {
  height: 18px;
}

.bar:nth-child(1) {
  height: 6px;
}
.bar:nth-child(2) {
  height: 9px;
}
.bar:nth-child(3) {
  height: 12px;
}
.bar:nth-child(4) {
  height: 15px;
}
.bar:nth-child(5) {
  height: 18px;
}

/* 激活的信号条按整体强度着色，并带同色辉光，告别一刀切的纯绿 */
.signal-bars.level-weak .bar.active {
  background: linear-gradient(180deg, #fca5a5, #ef4444);
  box-shadow: 0 0 6px rgba(239, 68, 68, 0.5);
}
.signal-bars.level-medium .bar.active {
  background: linear-gradient(180deg, #fcd34d, #f59e0b);
  box-shadow: 0 0 6px rgba(245, 158, 11, 0.45);
}
.signal-bars.level-strong .bar.active {
  background: linear-gradient(180deg, #86efac, #22c55e);
  box-shadow: 0 0 7px rgba(34, 197, 94, 0.5);
}

/* ========= 电池图标 ========= */
.battery {
  position: relative;
  width: 34px;
  height: 16px;
  border: 1.5px solid rgba(255, 255, 255, 0.7);
  border-radius: 4px;
  box-sizing: border-box;
  display: inline-block;
  padding: 1.5px;
  background:
    linear-gradient(180deg, rgba(255,255,255,0.05) 0%, rgba(0,0,0,0.12) 100%);
  box-shadow:
    inset 0 1px 1px rgba(255, 255, 255, 0.18),
    inset 0 -1px 1px rgba(0, 0, 0, 0.15);
  transition: border-color 0.3s ease, box-shadow 0.3s ease;
}

.battery-head {
  position: absolute;
  right: -4px;
  top: 50%;
  transform: translateY(-50%);
  width: 3px;
  height: 8px;
  background: rgba(255, 255, 255, 0.7);
  border-radius: 0 2px 2px 0;
  transition: background 0.3s ease;
}

.battery-level {
  height: 100%;
  border-radius: 2px;
  background: linear-gradient(90deg, #34d399 0%, #22c55e 100%);
  box-shadow: 0 0 6px rgba(52, 211, 153, 0.45), inset 0 1px 1px rgba(255, 255, 255, 0.35);
  transition: width 0.4s ease, background 0.3s ease, box-shadow 0.3s ease;
}

/* 中等电量（21%~50%）：琥珀色 */
.battery.medium .battery-level {
  background: linear-gradient(90deg, #fbbf24 0%, #f59e0b 100%);
  box-shadow: 0 0 6px rgba(251, 191, 36, 0.5), inset 0 1px 1px rgba(255, 255, 255, 0.3);
}

/* 低电量（<=20%）：红色 + 红边框 */
.battery.low {
  border-color: rgba(248, 113, 113, 0.75);
}
.battery.low .battery-head {
  background: rgba(248, 113, 113, 0.75);
}
.battery.low .battery-level {
  background: linear-gradient(90deg, #f87171 0%, #ef4444 100%);
  box-shadow: 0 0 8px rgba(248, 113, 113, 0.55), inset 0 1px 1px rgba(255, 255, 255, 0.3);
  animation: battery-low-pulse 1.6s ease-in-out infinite;
}

@keyframes battery-low-pulse {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.65; }
}

/* 充电中：金色边框光晕 + 脉冲 */
.battery.charging {
  border-color: rgba(252, 211, 77, 0.85);
  box-shadow:
    inset 0 1px 1px rgba(255, 255, 255, 0.18),
    inset 0 -1px 1px rgba(0, 0, 0, 0.15),
    0 0 8px rgba(252, 211, 77, 0.4);
  animation: battery-charge-glow 2s ease-in-out infinite;
}
.battery.charging .battery-head {
  background: rgba(252, 211, 77, 0.85);
}

@keyframes battery-charge-glow {
  0%, 100% { box-shadow:
    inset 0 1px 1px rgba(255, 255, 255, 0.18),
    inset 0 -1px 1px rgba(0, 0, 0, 0.15),
    0 0 6px rgba(252, 211, 77, 0.3); }
  50% { box-shadow:
    inset 0 1px 1px rgba(255, 255, 255, 0.18),
    inset 0 -1px 1px rgba(0, 0, 0, 0.15),
    0 0 12px rgba(252, 211, 77, 0.6); }
}

.battery-charging {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  font-size: 14px;
  line-height: 1;
  color: #fff8b3;
  text-shadow: 0 0 6px rgba(253, 224, 71, 0.95), 0 0 2px rgba(255, 255, 255, 0.6);
  display: none;
  z-index: 2;
  pointer-events: none;
}
.battery.charging .battery-charging {
  display: block;
}

/* 百分比文字 */
.battery-percent {
  padding-left: 5px;
  padding-bottom: 2px;
  font-size: 12px;
  font-weight: 700;
  color: rgba(255, 255, 255, 0.92);
  letter-spacing: 0.3px;
  white-space: nowrap;
}

/* 接口区域 */
.interface-section {
  margin-bottom: 24px;
}

.interface-section:last-child {
  margin-bottom: 0;
}

.interface-section h4 {
  font-size: 16px;
  font-weight: 600;
  color: rgba(255, 255, 255, 0.9);
  margin: 0 0 16px 0;
  padding-bottom: 8px;
  border-bottom: 2px solid rgba(255, 255, 255, 0.2);
}

/* 网络接口状态网格布局 */
.interface-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
  gap: 24px;
}

.info-grid-compact {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 12px;
}

.info-grid-compact .info-item {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.info-grid-compact .info-item .label {
  font-size: 11px;
  font-weight: 600;
  color: rgba(255, 255, 255, 0.6);
  text-transform: uppercase;
  letter-spacing: 0.5px;
}

.info-grid-compact .info-item .value {
  font-size: 13px;
  font-weight: 500;
  color: rgba(255, 255, 255, 0.9);
  word-break: break-all;
}

/* 流量统计 */
.traffic-stats {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
  gap: 16px;
}

.traffic-item {
  text-align: center;
  padding: 16px;
  background: rgba(255, 255, 255, 0.1);
  border-radius: 12px;
  border: 1px solid rgba(255, 255, 255, 0.2);
}

.traffic-label {
  font-size: 12px;
  font-weight: 600;
  color: rgba(255, 255, 255, 0.7);
  text-transform: uppercase;
  letter-spacing: 0.5px;
  margin-bottom: 8px;
}

.traffic-value {
  font-size: 18px;
  font-weight: 700;
  color: rgba(255, 255, 255, 0.9);
}

.traffic-value.upload {
  color: #fc8181;
}

.traffic-value.download {
  color: #68d391;
}

/* 每日流量记录（独立统计） */
.traffic-daily {
  margin-top: 18px;
  padding-top: 16px;
  border-top: 1px solid rgba(255, 255, 255, 0.15);
}

.traffic-daily-header {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
  margin-bottom: 12px;
}

.traffic-daily-title {
  font-size: 14px;
  font-weight: 600;
  color: rgba(255, 255, 255, 0.9);
}

.traffic-daily-sub {
  font-size: 12px;
  color: rgba(255, 255, 255, 0.55);
}

.traffic-daily-summary {
  display: flex;
  flex-wrap: wrap;
  gap: 12px 24px;
  margin-bottom: 12px;
  font-size: 13px;
  color: rgba(255, 255, 255, 0.7);
}

.traffic-daily-summary-item {
  display: flex;
  align-items: baseline;
  gap: 6px;
}

.traffic-daily-summary-item b {
  font-size: 15px;
  color: rgba(255, 255, 255, 0.95);
}

.traffic-daily-summary-item b.upload {
  color: #fc8181;
}

.traffic-daily-summary-item b.download {
  color: #68d391;
}

.traffic-daily-table {
  max-height: 260px;
  overflow-y: auto;
  border-radius: 10px;
  border: 1px solid rgba(255, 255, 255, 0.12);
}

.traffic-daily-row {
  display: grid;
  grid-template-columns: 1.4fr 1fr 1fr 1fr;
  gap: 8px;
  padding: 8px 12px;
  font-size: 12px;
  color: rgba(255, 255, 255, 0.85);
  border-bottom: 1px solid rgba(255, 255, 255, 0.07);
}

.traffic-daily-row:last-child {
  border-bottom: none;
}

.traffic-daily-row span {
  text-align: right;
}

.traffic-daily-row span:first-child {
  text-align: left;
}

.traffic-daily-row-head {
  position: sticky;
  top: 0;
  z-index: 1;
  font-weight: 600;
  color: rgba(255, 255, 255, 0.6);
  background: rgba(15, 23, 42, 0.92);
  backdrop-filter: blur(4px);
}

.traffic-daily-row .upload {
  color: #fc8181;
}

.traffic-daily-row .download {
  color: #68d391;
}

.traffic-daily-empty {
  padding: 14px 12px;
  font-size: 12px;
  text-align: center;
  color: rgba(255, 255, 255, 0.45);
}

@media (max-width: 560px) {
  .traffic-daily-row {
    grid-template-columns: 1.3fr 1fr 1fr 1fr;
    padding: 7px 8px;
    font-size: 11px;
  }
}

/* 响应式设计 */
@media (max-width: 768px) {
  .page {
    padding: 12px;
  }

  .page-header {
    flex-direction: column;
    gap: 16px;
    padding: 16px;
  }

  .title {
    font-size: 24px;
  }

  .uptime-value {
    font-size: 15px;
    line-height: 1.35;
    white-space: normal;
  }

  .controls {
    flex-direction: column;
    gap: 12px;
    width: 100%;
  }

  .top-status-controls {
    justify-content: center;
  }

  .quick-actions-grid {
    grid-auto-flow: row;
    grid-auto-columns: auto;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    width: 80%;
  }

  .content {
    grid-template-columns: 1fr;
    gap: 16px;
  }

  .info-grid {
    grid-template-columns: 1fr;
  }

  .interface-grid {
    grid-template-columns: 1fr;
  }

  .info-grid-compact {
    grid-template-columns: 1fr;
  }

  .traffic-stats {
    grid-template-columns: repeat(2, 1fr);
  }
}

@media (max-width: 1100px) {
  .page {
    padding: 8px;
  }

  .card-content {
    padding: 16px;
  }

  .device-stats {
    grid-template-columns: 1fr;
  }

  .traffic-item {
    padding: 12px;
  }

  .traffic-value {
    font-size: 16px;
  }
}

.mytable{caption-side: bottom;}
.mytable{border-collapse: collapse;}
.mytable,tr,td{border: 1px solid rgb(59, 104, 141);font-size: 14px;text-align: center;}
.dbmstyle{color: rgb(104, 211, 145)}

.hp {
  color: #d97706;
  font-weight: 600;
}
.psm {
  color: #059669;
  font-weight: 600;
}

.btn-disabled {
  background: #9ca3af;
  border-color: #9ca3af;
  color: #fff;
  cursor: not-allowed;
  opacity: 0.75;
}

/* 表格手机端横向滚动 */
.table-wrapper {
  width: 100%;
  overflow-x: auto;
  -webkit-overflow-scrolling: touch;
}

.table-wrapper .mytable {
  min-width: 720px;
  width: 100%;
}

/* 手机端仍然保持网络信息双列 */
@media (max-width: 768px) {
  .info-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 8px;
  }

  .info-item {
    padding: 8px;
    min-width: 0;
  }

  .info-item .label {
    font-size: 11px;
  }

  .info-item .value {
    font-size: 12px;
    line-height: 1.35;
    word-break: break-all;
    overflow-wrap: anywhere;
  }

  .card-content {
    padding: 12px;
  }
}
.child {
  width: 100%;
  max-width: 1600px;
  margin: 0 auto;
  padding: 16px;
  box-sizing: border-box;
}

.top-cards {
  grid-column: 1 / -1;
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 20px;
  width: 100%;
}

.top-cards .card {
  width: 100%;
  min-width: 0;
}

@media (max-width: 900px) {
  .top-cards {
    grid-template-columns: 1fr;
  }
}

.cpu-health-card {
  min-width: 0;
}

.cpu-health-layout {
  display: grid;
  grid-template-columns: 150px 1fr;
  align-items: center;
}

.cpu-pie-box {
  display: flex;
  align-items: center;
  justify-content: center;
}

.cpu-pie {
  width: 115px;
  height: 115px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  box-shadow:
    inset 0 0 0 1px rgba(255, 255, 255, 0.08),
    0 16px 34px rgba(0, 0, 0, 0.26);
}

.cpu-pie-inner {
  width: 80px;
  height: 80px;
  border-radius: 50%;
  background: #315697;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
}

.cpu-pie-value {
  font-size: 30px;
  font-weight: 900;
  line-height: 1;
  color: #fff;
}

.cpu-pie-text {
  margin-top: 8px;
  font-size: 13px;
  color: rgba(255, 255, 255, 0.62);
}

.cpu-core-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
}

.cpu-core-card {
  min-width: 0;
  padding: 10px 12px;
  padding-bottom: 16px;
  border-radius: 14px;
  background: rgba(255, 255, 255, 0.045);
  border: 1px solid rgba(255, 255, 255, 0.08);
}

.cpu-core-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 8px;
}

.cpu-core-name {
  font-size: 12px;
  font-weight: 700;
  color: rgba(255, 255, 255, 0.62);
}

.cpu-core-value {
  font-size: 16px;
  font-weight: 900;
  color: #fff;
}

.cpu-core-bar {
  height: 8px;
  border-radius: 999px;
  overflow: hidden;
  background: rgba(255, 255, 255, 0.12);
}

.cpu-core-fill {
  height: 100%;
  border-radius: 999px;
  background: linear-gradient(90deg, #4facfe 0%, #63e6be 100%);
  transition: width 0.25s ease;
}

.health-card {
  min-width: 0;
  padding: 18px;
  border-radius: 18px;
  background:
    radial-gradient(circle at top left, rgba(99, 230, 190, 0.12), transparent 38%),
    rgba(255, 255, 255, 0.045);
  border: 1px solid rgba(255, 255, 255, 0.08);
}

.health-title {
  font-size: 13px;
  font-weight: 800;
  letter-spacing: 0.04em;
  color: rgba(255, 255, 255, 0.68);
  margin-bottom: 16px;
}

.temp-gauges {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
}

.temp-gauges-wide {
  grid-template-columns: minmax(0, 1fr) minmax(0, 1.6fr);
}

.temp-chart {
  display: flex;
  flex-direction: column;
  gap: 6px;
  min-width: 0;
}

.temp-chart-head {
  display: flex;
  justify-content: space-between;
  align-items: baseline;
  font-size: 12px;
  font-weight: 700;
  color: rgba(255,255,255,0.6);
}

.temp-chart-peak {
  font-size: 11px;
  color: rgba(255,255,255,0.45);
  font-weight: 600;
}

.temp-chart-plot {
  display: flex;
  gap: 6px;
  flex: 1;
  min-height: 0;
}

.temp-ylabels {
  position: relative;
  width: 28px;
  flex-shrink: 0;
}

.temp-ylabels span {
  position: absolute;
  right: 0;
  transform: translateY(-50%);
  font-size: 9px;
  color: rgba(255,255,255,0.35);
  line-height: 1;
}

.temp-main {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.temp-chart-svg {
  width: 100%;
  height: 100%;
  min-height: 0;
  flex: 1;
  overflow: visible;
}

.temp-grid line {
  stroke: rgba(255,255,255,0.08);
  stroke-width: 1;
}

.temp-line {
  fill: none;
  stroke: #ff6b6b;
  stroke-width: 2;
  stroke-linejoin: round;
  stroke-linecap: round;
}

.temp-area {
  fill: rgba(255, 107, 107, 0.15);
  stroke: none;
}

.temp-xlabels {
  position: relative;
  height: 14px;
  flex-shrink: 0;
}

.temp-xlabels span {
  position: absolute;
  top: 2px;
  transform: translateX(-50%);
  font-size: 9px;
  color: rgba(255,255,255,0.35);
  line-height: 1;
  white-space: nowrap;
}

.temp-gauge {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
  min-width: 0;
}

.temp-ring {
  --ring-color: #63e6be;

  width: 104px;
  height: 104px;
  border-radius: 50%;
  display: grid;
  place-items: center;
  background:
    conic-gradient(
      var(--ring-color) 0 var(--percent),
      rgba(255, 255, 255, 0.13) var(--percent) 100%
    );
  transition: background 0.25s ease;
}

.temp-ring.normal {
  --ring-color: #63e6be;
}

.temp-ring.warning {
  --ring-color: #ffd166;
}

.temp-ring.danger {
  --ring-color: #ff6b6b;
}

.temp-ring-inner {
  width: 74px;
  height: 74px;
  border-radius: 50%;
  background: #315697;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
}

/* 暗色模式支持 */
@media (prefers-color-scheme: dark) {
  .page {
    color: white;
    background: linear-gradient(135deg, #0f172a 0%, #1e293b 50%, #334155 100%);
  }

  .page-header,
  .card,
  .loading,
  .error,
  .empty {
    background: rgba(15, 23, 42, 0.8);
    border-color: rgba(255, 255, 255, 0.1);
  }

  .title,
  .card-header h3,
  .info-item .value,
  .traffic-value {
    color: #f1f5f9;
  }

  .status-text,
  .info-item .label,
  .traffic-label {
    color: #cbd5e1;
  }

  .card-header {
    background: rgba(30, 41, 59, 0.5);
  }

  .cpu-pie-inner {
    background: #263144;
  }

  .temp-ring-inner {
    background: #263144;
  }

  .interface-section h4 {
    color: #f1f5f9;
    border-bottom-color: rgba(255, 255, 255, 0.1);
  }
}


.temp-ring-inner strong {
  font-size: 22px;
  line-height: 1;
  color: #fff;
}

.temp-ring-inner span {
  margin-top: 6px;
  font-size: 12px;
  color: rgba(255,255,255,0.6);
}

.temp-state {
  padding: 4px 10px;
  border-radius: 999px;
  font-size: 12px;
  font-weight: 800;
  background: rgba(255,255,255,0.08);
}

.temp-state.normal {
  color: #63e6be;
  background: rgba(99, 230, 190, 0.14);
}

.temp-state.warning {
  color: #ffd166;
  background: rgba(255, 209, 102, 0.14);
}

.temp-state.danger {
  color: #ff6b6b;
  background: rgba(255, 107, 107, 0.14);
}

.memory-health-card {
  display: flex;
  flex-direction: column;
  justify-content: center;
}

.memory-big {
  font-size: 46px;
  font-weight: 900;
  line-height: 1;
  color: #ffffff;
}

.memory-detail {
  margin-top: 8px;
  font-size: 18px;
  font-weight: 800;
  color: rgba(255,255,255,0.9);
}

.memory-detail span {
  font-size: 14px;
  color: rgba(255,255,255,0.55);
}

.memory-stack {
  margin-top: 18px;
  height: 16px;
  border-radius: 999px;
  overflow: hidden;
  background: rgba(255,255,255,0.12);
  box-shadow: inset 0 0 0 1px rgba(255,255,255,0.05);
}

.memory-stack-fill {
  height: 100%;
  border-radius: 999px;
  background: linear-gradient(90deg, #63e6be 0%, #4facfe 100%);
}

.memory-caption {
  margin-top: 10px;
  font-size: 12px;
  color: rgba(255,255,255,0.48);
}

@media (max-width: 100px) {
  .cpu-health-layout {
    grid-template-columns: 1fr;
  }

  .cpu-core-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

/* 连接设备数量可点击链接 */
.device-count-link {
  background: none;
  border: none;
  padding: 0;
  font-size: inherit;
  font-weight: inherit;
  color: rgba(147, 210, 255, 0.9);
  cursor: pointer;
  text-decoration: underline;
  text-underline-offset: 2px;
  transition: color 0.2s ease;
}
.device-count-link:hover {
  color: #ffffff;
}

.local-speedtest-panel {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.local-speedtest-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 10px;
  padding: 14px;
  border: 1px solid rgba(255, 255, 255, 0.14);
  border-radius: 12px;
  background: rgba(255, 255, 255, 0.08);
}

.local-speedtest-hint {
  margin-top: 6px;
  color: rgba(255, 255, 255, 0.62);
  font-size: 12px;
  line-height: 1.5;
}

.local-speedtest-url-field {
  flex: 1 1 260px;
  width: min(360px, 100%);
  min-width: 0;
  display: flex;
  flex-direction: column;
}
.local-speedtest-url {
  width: 100%;
}

.local-speedtest-options {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
}

.local-speedtest-option {
  min-width: 0;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 12px 14px;
  border: 1px solid rgba(255, 255, 255, 0.12);
  border-radius: 12px;
  background: rgba(255, 255, 255, 0.08);
}

.local-speedtest-option > span {
  color: rgba(255, 255, 255, 0.78);
  font-size: 13px;
  font-weight: 700;
  white-space: nowrap;
}

.local-speedtest-option .el-input-number {
  width: 120px;
}

.local-speedtest-meter {
  padding: 18px;
  border: 1px solid rgba(96, 165, 250, 0.22);
  border-radius: 14px;
  background: linear-gradient(135deg, rgba(15, 23, 42, 0.2), rgba(14, 165, 233, 0.12));
}

.local-speedtest-value {
  color: #ffffff;
  font-size: 34px;
  font-weight: 700;
  line-height: 1.1;
  letter-spacing: 0;
}

.local-speedtest-label {
  margin: 6px 0 14px;
  color: rgba(255, 255, 255, 0.62);
  font-size: 12px;
}

.local-speedtest-chart {
  margin-top: 14px;
  padding: 12px 14px;
  border: 1px solid rgba(96, 165, 250, 0.22);
  border-radius: 14px;
  background: rgba(15, 23, 42, 0.18);
}
.local-speedtest-chart-head {
  display: flex;
  justify-content: space-between;
  align-items: baseline;
  margin-bottom: 8px;
  font-size: 12px;
  color: rgba(255, 255, 255, 0.6);
}
.local-speedtest-chart-head .lst-peak {
  color: #7dd3fc;
  font-weight: 700;
}
.local-speedtest-plot {
  display: flex;
  align-items: flex-start;
}
.lst-ylabels {
  position: relative;
  flex: 0 0 34px;
  width: 34px;
  height: 90px;
  overflow: visible;
}
.lst-ylabels span {
  position: absolute;
  right: 6px;
  transform: translateY(-50%);
  font-size: 10px;
  line-height: 1;
  color: rgba(255, 255, 255, 0.45);
  white-space: nowrap;
}
.lst-main {
  flex: 1 1 auto;
  min-width: 0;
}
.local-speedtest-chart-svg {
  display: block;
  width: 100%;
  height: 90px;
}
.lst-xlabels {
  position: relative;
  height: 14px;
  margin-top: 3px;
  overflow: visible;
}
.lst-xlabels span {
  position: absolute;
  transform: translateX(-50%);
  font-size: 10px;
  line-height: 1;
  color: rgba(255, 255, 255, 0.45);
  white-space: nowrap;
}
.local-speedtest-chart-svg .lst-grid line {
  stroke: rgba(255, 255, 255, 0.1);
  stroke-width: 1;
  vector-effect: non-scaling-stroke;
}
.local-speedtest-chart-svg .lst-line {
  fill: none;
  stroke: #38bdf8;
  stroke-width: 2;
  stroke-linejoin: round;
  stroke-linecap: round;
}
.local-speedtest-chart-svg .lst-area {
  fill: rgba(56, 189, 248, 0.14);
  stroke: none;
}

.local-speedtest-stats {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 10px;
}

.local-speedtest-stats > div {
  min-width: 0;
  padding: 12px;
  border-radius: 12px;
  border: 1px solid rgba(255, 255, 255, 0.12);
  background: rgba(255, 255, 255, 0.08);
}

.local-speedtest-stats span {
  display: block;
  margin-bottom: 6px;
  color: rgba(255, 255, 255, 0.58);
  font-size: 12px;
}

.local-speedtest-stats strong {
  display: block;
  color: #ffffff;
  font-size: 15px;
  font-weight: 650;
  word-break: break-word;
}

.local-speedtest-message {
  min-height: 20px;
  color: rgba(255, 255, 255, 0.72);
  font-size: 13px;
}

.system-tools-tabs :deep(.el-tabs__item) {
  color: rgba(255, 255, 255, 0.7);
}
.system-tools-tabs :deep(.el-tabs__item.is-active) {
  color: #ffffff;
}
.system-tools-tabs :deep(.el-tabs__active-bar) {
  background: #7dd3fc;
}
.system-tool-panel {
  display: flex;
  flex-direction: column;
  gap: 14px;
}
.sms-forward-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}
.system-tool-section {
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 14px;
  border: 1px solid rgba(255, 255, 255, 0.12);
  border-radius: 12px;
  background: rgba(255, 255, 255, 0.08);
}
.system-tool-section-title {
  color: rgba(255, 255, 255, 0.86);
  font-size: 13px;
  font-weight: 700;
}
.system-tool-actions,
.system-tool-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;
}
/* 短信操作按钮：等宽填充，避免 loading 图标导致按钮忽大忽小 */
.system-tool-actions .el-button {
  flex: 1 1 0;
  min-width: 0;
  margin-left: 0 !important;
}
.sms-forward-switches {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
}
.sms-forward-hint {
  color: rgba(255, 255, 255, 0.58);
  font-size: 12px;
  line-height: 1.5;
}
.system-tool-hint {
  margin-top: 6px;
  color: rgba(255, 255, 255, 0.58);
  font-size: 12px;
}
.sms-message-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
  max-height: 280px;
  overflow: auto;
}
.sms-message-item {
  padding: 12px;
  border: 1px solid rgba(255, 255, 255, 0.12);
  border-radius: 12px;
  background: rgba(15, 23, 42, 0.18);
}
.sms-message-meta {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  margin-bottom: 8px;
  color: rgba(255, 255, 255, 0.58);
  font-size: 12px;
}
.sms-message-meta strong {
  color: rgba(255, 255, 255, 0.9);
}
.sms-message-content {
  color: rgba(255, 255, 255, 0.86);
  font-size: 13px;
  line-height: 1.55;
  white-space: pre-wrap;
  word-break: break-word;
}
.system-tool-empty {
  padding: 18px;
  color: rgba(255, 255, 255, 0.56);
  text-align: center;
}
.rc-local-editor :deep(.el-textarea__inner) {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  line-height: 1.5;
}

.hosts-editor :deep(.el-textarea__inner) {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 0.8rem;
  line-height: 1.55;
}

.hosts-stat-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 10px;
}

.hosts-stat-item {
  border: 1px solid rgba(255, 255, 255, 0.08);
  border-radius: 8px;
  padding: 10px;
  background: rgba(255, 255, 255, 0.04);
  text-align: center;
}

.hosts-stat-label {
  display: block;
  font-size: 0.7rem;
  opacity: 0.66;
  margin-bottom: 4px;
}

.hosts-stat-value {
  display: block;
  font-size: 0.9rem;
  font-weight: 700;
  word-break: break-word;
}

.hosts-stat-value.hosts-ok {
  color: #95ffb2;
}

.hosts-stat-value.hosts-warn {
  color: #ffc299;
}

.hosts-readonly-warn {
  margin-top: 10px;
  padding: 8px 12px;
  border-radius: 8px;
  background: rgba(255, 144, 84, 0.12);
  color: #ffc299;
  font-size: 0.75rem;
}

/* Hosts 操作按钮：按钮多时自适应换行，保持内容宽度不挤压 */
.hosts-actions .el-button {
  flex: 0 0 auto;
  min-width: auto;
}

@media (max-width: 760px) {
  .hosts-stat-grid {
    grid-template-columns: 1fr 1fr;
  }
  .hosts-actions {
    justify-content: flex-start;
    flex-wrap: wrap;
    gap: 8px;
  }
  .hosts-actions .el-button {
    flex: 1 1 calc(50% - 4px);
    min-width: 0;
  }
}

@media (max-width: 420px) {
  .hosts-actions .el-button {
    flex: 1 1 100%;
  }
}

/* ── 小区基站查询 ── */
.cell-status {
  margin-bottom: 10px;
  font-size: 12px;
  color: rgba(255, 255, 255, 0.6);
}
.cell-upload-area {
  padding: 16px;
  border: 1px dashed rgba(255, 255, 255, 0.15);
  border-radius: 8px;
  text-align: center;
}
.cell-upload-hint {
  font-size: 12px;
  color: rgba(255, 255, 255, 0.5);
  margin-bottom: 10px;
}
.cell-query-tabs {
  margin-bottom: 10px;
  overflow-x: auto;
}
.cell-query-tabs .el-button-group {
  flex-wrap: wrap;
}
.cell-query-input {
  display: flex;
  gap: 8px;
  margin-bottom: 10px;
}
.cell-query-input .el-input {
  flex: 1;
}
.cell-auto-panel {
  text-align: center;
  padding: 10px;
}
.cell-results {
  margin-top: 12px;
}
.cell-device-info {
  background: rgba(79, 195, 247, 0.1);
  border: 1px solid rgba(79, 195, 247, 0.2);
  border-radius: 8px;
  padding: 10px;
  margin-bottom: 10px;
}
.cell-device-title {
  font-size: 11px;
  color: rgba(79, 195, 247, 0.8);
  margin-bottom: 6px;
}
.cell-device-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 4px;
  font-size: 12px;
  color: #fff;
}
.cell-result-item {
  background: rgba(255, 255, 255, 0.06);
  border-radius: 8px;
  padding: 12px;
  margin-bottom: 8px;
}
.cell-result-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}
.cell-result-name {
  font-size: 14px;
  font-weight: 600;
  color: #fff;
}
.cell-result-sn {
  opacity: 0.5;
  font-size: 12px;
}
.cell-result-mfr {
  font-size: 11px;
  padding: 2px 8px;
  border-radius: 10px;
  background: rgba(255, 255, 255, 0.1);
  color: #81c784;
}
.cell-result-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 6px;
}
.cell-result-field {
  display: flex;
  flex-direction: column;
  min-width: 0;
}
.cell-field-wide {
  grid-column: 1 / -1;
}
.cell-field-label {
  font-size: 11px;
  color: rgba(255, 255, 255, 0.5);
}
.cell-field-value {
  font-size: 13px;
  color: #fff;
  word-break: break-all;
}
.cell-result-cell {
  background: rgba(129, 199, 132, 0.08);
  border: 1px solid rgba(129, 199, 132, 0.15);
  border-radius: 6px;
  padding: 8px;
  margin-top: 6px;
}
.cell-cell-title {
  font-size: 10px;
  color: rgba(129, 199, 132, 0.7);
  margin-bottom: 4px;
}
.cell-result-map {
  margin-top: 6px;
}
.cell-map-link {
  font-size: 11px;
  color: #4fc3f7;
  text-decoration: none;
}
.cell-map-link:hover {
  text-decoration: underline;
}
.cell-more-hint {
  text-align: center;
  padding: 4px;
  opacity: 0.4;
  font-size: 11px;
}
.cell-empty {
  text-align: center;
  padding: 20px;
  color: rgba(255, 255, 255, 0.4);
  font-size: 13px;
}

@media (max-width: 760px) {
  .cell-device-grid {
    grid-template-columns: 1fr 1fr;
  }
  .cell-query-tabs {
    overflow-x: auto;
    -webkit-overflow-scrolling: touch;
  }
  .cell-query-tabs .el-button-group {
    flex-wrap: nowrap;
  }
}

@media (max-width: 560px) {
  .cell-device-grid {
    grid-template-columns: 1fr;
  }
  .cell-query-input {
    flex-direction: column;
  }
  .cell-query-input .el-input {
    width: 100%;
  }
}

@media (max-width: 560px) {
  .sms-forward-grid {
    grid-template-columns: 1fr;
  }
  .sms-forward-switches {
    grid-template-columns: 1fr;
  }
  .local-speedtest-header {
    flex-direction: column;
    gap: 10px;
    padding: 12px;
  }
  .local-speedtest-url-field {
    width: 100%;
    flex: 0 1 auto;
  }
  .local-speedtest-options {
    /* 移动端也保持两列同一行，不堆成两行 */
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 8px;
  }
  .local-speedtest-option {
    padding: 8px 10px;
    gap: 8px;
  }
  .local-speedtest-option > span {
    font-size: 12px;
    flex: 0 0 auto;
  }
  .local-speedtest-option .el-input-number {
    width: auto;
    flex: 1 1 auto;
    min-width: 0;
  }
  .local-speedtest-stats {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .local-speedtest-meter {
    padding: 14px;
  }
  .local-speedtest-value {
    font-size: 28px;
  }
  .local-speedtest-hint {
    font-size: 11px;
    line-height: 1.45;
  }
}

</style>

<!-- 无线设备弹窗的样式必须放在非 scoped 块中：
     Element Plus 的 el-dialog 会 teleport 到 body，
     scoped CSS 的 data-v 属性无法可靠传递到弹窗内部。 -->
<style>
.wireless-dialog.el-dialog {
  --el-text-color-primary: rgba(255, 255, 255, 0.92);
  --el-text-color-regular: rgba(255, 255, 255, 0.82);
  --el-text-color-placeholder: rgba(255, 255, 255, 0.45);
  --el-fill-color-blank: rgba(255, 255, 255, 0.08);
  --el-border-color: rgba(255, 255, 255, 0.18);
  --el-border-color-hover: rgba(255, 255, 255, 0.38);
  --el-input-bg-color: rgba(255, 255, 255, 0.08);
  --el-input-border-color: rgba(255, 255, 255, 0.18);
  --el-input-hover-border-color: rgba(255, 255, 255, 0.38);
  --el-input-focus-border-color: rgba(96, 165, 250, 0.9);
  background: linear-gradient(135deg, #1e3c72 0%, #2a5298 60%, #3b82f6 100%) !important;
  border: 1px solid rgba(255, 255, 255, 0.3) !important;
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.4) !important;
  border-radius: 16px !important;
  max-height: 80vh;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}
.wireless-dialog.el-dialog .el-dialog__header {
  background: transparent;
  border-bottom: 1px solid rgba(255, 255, 255, 0.08);
  padding: 18px 22px 14px;
  margin-right: 0;
}
.wireless-dialog.el-dialog .el-dialog__title {
  color: #ffffff !important;
  font-size: 18px;
  font-weight: 600;
}
.wireless-dialog.el-dialog .el-dialog__headerbtn {
  top: 14px;
  right: 14px;
}
.wireless-dialog.el-dialog .el-dialog__headerbtn .el-dialog__close {
  color: rgba(255, 255, 255, 0.65) !important;
  font-size: 20px;
}
.wireless-dialog.el-dialog .el-dialog__headerbtn:hover .el-dialog__close {
  color: #ffffff !important;
}
.wireless-dialog.el-dialog .el-dialog__body {
  padding: 18px 22px;
  flex: 1;
  overflow-y: auto;
  -webkit-overflow-scrolling: touch;
  color: rgba(255, 255, 255, 0.9);
}
.wireless-dialog.el-dialog .el-dialog__footer {
  background: transparent;
  border-top: 1px solid rgba(255, 255, 255, 0.08);
  padding: 12px 22px;
}
.wireless-dialog.el-dialog .el-button {
  background: rgba(255, 255, 255, 0.15);
  border: 1px solid rgba(255, 255, 255, 0.3);
  color: rgba(255, 255, 255, 0.9);
}
.wireless-dialog.el-dialog .el-button:hover {
  background: rgba(255, 255, 255, 0.25);
  border-color: rgba(255, 255, 255, 0.5);
  color: #ffffff;
}

/* el-input-number 加减按钮：默认用浅色填充(--el-fill-color-light)，在深色弹窗里很突兀，这里统一成深色玻璃风格 */
.wireless-dialog .el-input-number__decrease,
.wireless-dialog .el-input-number__increase {
  background: rgba(255, 255, 255, 0.08);
  color: rgba(255, 255, 255, 0.75);
}
.wireless-dialog .el-input-number__decrease:hover,
.wireless-dialog .el-input-number__increase:hover {
  background: rgba(255, 255, 255, 0.18);
  color: #ffffff;
}
.wireless-dialog .el-input-number.is-disabled .el-input-number__decrease,
.wireless-dialog .el-input-number.is-disabled .el-input-number__increase,
.wireless-dialog .el-input-number__decrease.is-disabled,
.wireless-dialog .el-input-number__increase.is-disabled {
  background: rgba(255, 255, 255, 0.04);
  color: rgba(255, 255, 255, 0.3);
}

/* 设备卡片网格 */
.wireless-dialog .wireless-device-list {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
  gap: 12px;
}
.wireless-dialog .wireless-device-item {
  background: rgba(255, 255, 255, 0.1);
  backdrop-filter: blur(20px);
  border-radius: 12px;
  padding: 14px 16px;
  border: 1px solid rgba(255, 255, 255, 0.22);
  transition: transform 0.2s ease, box-shadow 0.2s ease;
}
.wireless-dialog .wireless-device-item:hover {
  transform: translateY(-2px);
  box-shadow: 0 8px 20px rgba(0, 0, 0, 0.2);
}
.wireless-dialog .wireless-device-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 10px;
}
.wireless-dialog .wireless-device-name {
  font-size: 15px;
  font-weight: 700;
  color: rgba(255, 255, 255, 0.95);
  word-break: break-all;
}
.wireless-dialog .wireless-device-type-tag {
  padding: 2px 8px;
  border-radius: 6px;
  font-size: 11px;
  font-weight: 700;
  flex: 0 0 auto;
  text-transform: uppercase;
  letter-spacing: 0.5px;
}
.wireless-dialog .tag-5g {
  background: rgba(56, 189, 248, 0.18);
  color: #7dd3fc;
  border: 1px solid rgba(56, 189, 248, 0.34);
}
.wireless-dialog .tag-24g {
  background: rgba(72, 187, 120, 0.2);
  color: #7ee787;
  border: 1px solid rgba(72, 187, 120, 0.3);
}
.wireless-dialog .tag-ethernet {
  background: rgba(167, 139, 250, 0.2);
  color: #c4b5fd;
  border: 1px solid rgba(167, 139, 250, 0.36);
}

/* 分段标题（无线 / 有线） */
.wireless-dialog .device-section-spaced {
  margin-top: 20px;
}
.wireless-dialog .device-section-title {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 0 0 10px;
  font-size: 12px;
  font-weight: 700;
  color: rgba(255, 255, 255, 0.65);
  text-transform: uppercase;
  letter-spacing: 1.5px;
}
.wireless-dialog .device-section-count {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 22px;
  height: 18px;
  padding: 0 6px;
  border-radius: 9px;
  background: rgba(255, 255, 255, 0.14);
  color: #ffffff;
  font-size: 11px;
  font-weight: 700;
  letter-spacing: 0;
}
.wireless-dialog .wireless-device-info {
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.wireless-dialog .wireless-info-row {
  display: flex;
  align-items: baseline;
  gap: 8px;
  font-size: 13px;
}
.wireless-dialog .wireless-info-label {
  color: rgba(255, 255, 255, 0.6);
  flex: 0 0 60px;
  font-size: 11px;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.5px;
}
.wireless-dialog .wireless-info-value {
  color: rgba(255, 255, 255, 0.9);
  word-break: break-all;
  font-weight: 500;
}
/* 信号强度分级配色 */
.wireless-dialog .wireless-info-value.signal-strong { color: #52db5d; font-weight: 700; }
.wireless-dialog .wireless-info-value.signal-good   { color: #2bc8ae; font-weight: 700; }
.wireless-dialog .wireless-info-value.signal-fair   { color: #dc8811; font-weight: 700; }
.wireless-dialog .wireless-info-value.signal-weak   { color: #e03737; font-weight: 700; }

/* 加载状态 spinner 颜色 */
.wireless-dialog .loading-spinner {
  border: 3px solid rgba(255, 255, 255, 0.2);
  border-top-color: #ffffff;
  border-radius: 50%;
  animation: spin 1s linear infinite;
}

/* 暗色系统模式 */
@media (prefers-color-scheme: dark) {
  .wireless-dialog.el-dialog {
    background: linear-gradient(135deg, #0f172a 0%, #1e293b 60%, #334155 100%) !important;
    border-color: rgba(255, 255, 255, 0.1) !important;
  }
  .wireless-dialog .wireless-device-item {
    background: rgba(15, 23, 42, 0.7);
    border-color: rgba(255, 255, 255, 0.1);
  }
}

/* ============== 修复系统时间弹窗样式 ============== */
.ft-desc {
  font-size: 13px;
  line-height: 1.7;
  color: rgba(255, 255, 255, 0.72);
  margin-bottom: 14px;
}
.ft-desc b {
  color: rgba(255, 255, 255, 0.92);
}
.ft-device-info {
  font-size: 12px;
  font-family: 'JetBrains Mono', 'Fira Code', monospace;
  color: #7CFC00;
  background: rgba(0, 0, 0, 0.35);
  border: 1px solid rgba(255, 255, 255, 0.1);
  border-radius: 8px;
  padding: 10px 14px;
  margin: 0 0 10px;
  white-space: pre-wrap;
  word-break: break-all;
  line-height: 1.6;
}
.ft-log {
  background: rgba(0, 0, 0, 0.5);
  color: #9f9;
  border: 1px solid rgba(255, 255, 255, 0.12);
  border-radius: 8px;
  font-size: 11px;
  line-height: 1.6;
  white-space: pre-wrap;
  word-break: break-all;
  min-height: 80px;
  max-height: 200px;
  overflow: auto;
  padding: 10px 14px;
  margin: 0 0 12px;
  font-family: 'JetBrains Mono', 'Fira Code', monospace;
}
.ft-actions {
  display: flex;
  gap: 10px;
  margin-top: 14px;
}
.ft-note {
  font-size: 10px;
  color: rgba(255, 255, 255, 0.4);
  margin-top: 12px;
  line-height: 1.7;
  border-top: 1px solid rgba(255, 255, 255, 0.08);
  padding-top: 10px;
}

/* ============== SIM 切卡弹窗样式 ============== */
.sim-netinfo {
  font-size: 13px;
  color: #7CFC00;
  background: rgba(0, 0, 0, 0.3);
  border: 1px solid rgba(255, 255, 255, 0.1);
  border-radius: 8px;
  padding: 10px 14px;
  margin-bottom: 12px;
  text-align: center;
  font-family: 'JetBrains Mono', monospace;
}
.sim-warning {
  font-size: 11px;
  color: rgba(255, 153, 153, 0.85);
  background: rgba(255, 70, 70, 0.08);
  border: 1px solid rgba(255, 90, 90, 0.2);
  border-radius: 8px;
  padding: 10px 14px;
  margin-bottom: 12px;
  line-height: 1.7;
}
.sim-actions {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
}
.sim-log {
  display: block;
  max-height: 180px;
  overflow: auto;
  white-space: pre-wrap;
  word-break: break-word;
  border: 1px solid rgba(255, 255, 255, 0.12);
  border-radius: 8px;
  background: rgba(0, 0, 0, 0.35);
  padding: 10px 12px;
  margin-top: 12px;
  font-family: 'JetBrains Mono', monospace;
  font-size: 11px;
  line-height: 1.5;
  color: #9f9;
}

/* ============== Tailscale 弹窗样式 ============== */
.ts-status-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 8px;
  margin: 0 0 12px;
}
.ts-stat {
  border: 1px solid rgba(255, 255, 255, 0.12);
  border-radius: 8px;
  padding: 8px 10px;
  background: rgba(0, 0, 0, 0.2);
  min-height: 52px;
}
.ts-stat label {
  display: block;
  color: rgba(255, 255, 255, 0.5);
  font-size: 11px;
  margin-bottom: 3px;
}
.ts-stat span {
  display: block;
  font-size: 12px;
  line-height: 1.4;
}
.ts-ok { color: #67c23a; }
.ts-warn { color: #e6a23c; }
.ts-muted { color: rgba(255, 255, 255, 0.4); }
.ts-code {
  font-family: 'JetBrains Mono', 'Fira Code', monospace;
  font-size: 11px;
}
.ts-card {
  border: 1px solid rgba(255, 255, 255, 0.12);
  border-radius: 8px;
  background: rgba(255, 255, 255, 0.03);
  padding: 10px;
  margin: 10px 0;
}
.ts-title {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin: 0 0 8px;
}
.ts-title strong {
  font-size: 13px;
  color: rgba(255, 255, 255, 0.9);
}
.ts-row {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  margin: 6px 0;
}
.ts-row > label {
  min-width: 90px;
  color: rgba(255, 255, 255, 0.5);
  font-size: 12px;
}
.ts-actions {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
  margin-top: 12px;
}
.ts-log {
  display: block;
  max-height: 160px;
  overflow: auto;
  white-space: pre-wrap;
  word-break: break-word;
  border: 1px solid rgba(255, 255, 255, 0.12);
  border-radius: 8px;
  background: rgba(0, 0, 0, 0.35);
  padding: 10px 12px;
  margin-top: 10px;
  font-family: 'JetBrains Mono', 'Fira Code', monospace;
  font-size: 11px;
  line-height: 1.5;
  color: #9f9;
}
@media (max-width: 480px) {
  .ts-status-grid { grid-template-columns: repeat(2, 1fr); }
}

/* ============== Mihomo 弹窗 - 深色玻璃风格 ============== */
.mm-dialog.el-dialog {
  /* 通过覆盖 Element Plus CSS 变量级联到所有子组件 */
  --el-text-color-primary: rgba(255, 255, 255, 0.92);
  --el-text-color-regular: rgba(255, 255, 255, 0.8);
  --el-text-color-secondary: rgba(255, 255, 255, 0.6);
  --el-text-color-placeholder: rgba(255, 255, 255, 0.45);
  --el-bg-color: transparent;
  --el-bg-color-overlay: rgba(255, 255, 255, 0.06);
  --el-bg-color-page: transparent;
  --el-fill-color: rgba(255, 255, 255, 0.08);
  --el-fill-color-light: rgba(255, 255, 255, 0.05);
  --el-fill-color-lighter: rgba(255, 255, 255, 0.03);
  --el-fill-color-blank: transparent;
  --el-border-color: rgba(255, 255, 255, 0.18);
  --el-border-color-light: rgba(255, 255, 255, 0.12);
  --el-border-color-lighter: rgba(255, 255, 255, 0.08);
  --el-border-color-extra-light: rgba(255, 255, 255, 0.05);
  --el-disabled-bg-color: rgba(255, 255, 255, 0.04);
  --el-disabled-text-color: rgba(255, 255, 255, 0.35);
  --el-disabled-border-color: rgba(255, 255, 255, 0.1);

  background: linear-gradient(135deg, #1e3c72 0%, #2a5298 60%, #3b82f6 100%) !important;
  border: 1px solid rgba(255, 255, 255, 0.3) !important;
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.4) !important;
  border-radius: 16px !important;
  max-height: 92vh;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  color: rgba(255, 255, 255, 0.9);
}

/* Header / Footer / Body */
.mm-dialog.el-dialog .el-dialog__header {
  background: transparent;
  border-bottom: 1px solid rgba(255, 255, 255, 0.08);
  padding: 18px 22px 14px;
  margin-right: 0;
  flex-shrink: 0;
}
.mm-dialog.el-dialog .el-dialog__title {
  color: #ffffff !important;
  font-size: 18px;
  font-weight: 600;
}
.mm-dialog.el-dialog .el-dialog__headerbtn {
  top: 14px;
  right: 14px;
}
.mm-dialog.el-dialog .el-dialog__headerbtn .el-dialog__close {
  color: rgba(255, 255, 255, 0.65) !important;
  font-size: 20px;
}
.mm-dialog.el-dialog .el-dialog__headerbtn:hover .el-dialog__close {
  color: #ffffff !important;
}
.mm-dialog.el-dialog .el-dialog__body {
  padding: 0;
  flex: 1;
  overflow-y: auto;
  -webkit-overflow-scrolling: touch;
  color: rgba(255, 255, 255, 0.9);
}
.mm-dialog.el-dialog .el-dialog__footer {
  background: transparent;
  border-top: 1px solid rgba(255, 255, 255, 0.08);
  padding: 12px 22px;
  flex-shrink: 0;
}

/* Tabs */
.mm-dialog .mm-tabs {
  border: none;
  box-shadow: none;
  background: transparent;
}
.mm-dialog .el-tabs--border-card {
  background: transparent;
}
.mm-dialog .el-tabs--border-card > .el-tabs__header {
  background: rgba(255, 255, 255, 0.04);
  border-bottom: 1px solid rgba(255, 255, 255, 0.1);
  margin-bottom: 0;
  flex-shrink: 0;
}
.mm-dialog .el-tabs--border-card > .el-tabs__header .el-tabs__item {
  color: rgba(255, 255, 255, 0.65);
  border-right: 1px solid rgba(255, 255, 255, 0.06);
  background: transparent;
  transition: color 0.2s ease, background 0.2s ease;
}
.mm-dialog .el-tabs--border-card > .el-tabs__header .el-tabs__item:hover {
  color: rgba(255, 255, 255, 0.95);
  background: rgba(255, 255, 255, 0.05);
}
.mm-dialog .el-tabs--border-card > .el-tabs__header .el-tabs__item.is-active {
  color: #ffffff;
  background: rgba(255, 255, 255, 0.1);
  border-right-color: rgba(255, 255, 255, 0.1);
}
.mm-dialog .el-tabs__content {
  padding: 16px;
}

/* 内部 mh-* 组件 */
.mm-dialog .mh-status-card,
.mm-dialog .mh-install-version-card {
  background: rgba(255, 255, 255, 0.08);
  border: 1px solid rgba(255, 255, 255, 0.12);
  border-radius: 12px;
  padding: 14px 16px;
  margin-bottom: 14px;
  backdrop-filter: blur(10px);
}
.mm-dialog .mh-status-row { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; margin-bottom: 12px; }
.mm-dialog .mh-meta { font-size: 12px; color: rgba(255, 255, 255, 0.55); }
.mm-dialog .mh-dir { word-break: break-all; }
.mm-dialog .mh-info-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 8px; }
.mm-dialog .mh-info-item { display: flex; flex-direction: column; align-items: flex-start; gap: 3px; }
.mm-dialog .mh-info-item > .el-tag { align-self: flex-start; }
.mm-dialog .mh-info-label {
  font-size: 11px;
  color: rgba(255, 255, 255, 0.55);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.5px;
}
.mm-dialog .mh-info-value {
  font-size: 13px;
  color: rgba(255, 255, 255, 0.92);
  font-weight: 500;
  word-break: break-all;
}
.mm-dialog .mh-info-value a {
  color: #7dd3fc;
}
.mm-dialog .mh-info-value a:hover {
  color: #bae6fd;
}
.mm-dialog .mh-control-row { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; margin-bottom: 8px; }
.mm-dialog .mh-autostart-row {
  display: flex; align-items: center; gap: 10px; flex-wrap: wrap;
  margin-top: 12px; padding-top: 12px;
  border-top: 1px solid rgba(255, 255, 255, 0.1);
}
.mm-dialog .mh-output {
  background: rgba(0, 0, 0, 0.4);
  color: #c8d4e8;
  border: 1px solid rgba(255, 255, 255, 0.08);
  padding: 10px 12px;
  border-radius: 8px;
  font-size: 11px;
  line-height: 1.6;
  max-height: 130px;
  overflow-y: auto;
  white-space: pre-wrap;
  word-break: break-all;
  margin-top: 10px;
  font-family: 'JetBrains Mono', 'Fira Code', 'Consolas', monospace;
}
.mm-dialog .mh-data-header { display: flex; align-items: center; justify-content: space-between; margin-bottom: 8px; flex-wrap: wrap; gap: 8px; }
.mm-dialog .mh-version-row { display: flex; align-items: center; gap: 6px; flex-wrap: wrap; }
.mm-dialog .mh-progress-area {
  background: rgba(255, 255, 255, 0.06);
  border: 1px solid rgba(255, 255, 255, 0.1);
  border-radius: 8px;
  padding: 12px;
}
.mm-dialog .mh-table-wrap { overflow-x: auto; -webkit-overflow-scrolling: touch; }
.mm-dialog .mh-config-toolbar {
  display: flex; align-items: center; justify-content: space-between;
  margin-bottom: 10px; flex-wrap: wrap; gap: 6px;
}
.mm-dialog .mh-config-error {
  color: #fca5a5;
  font-size: 12px;
  margin-bottom: 6px;
  background: rgba(220, 38, 38, 0.15);
  padding: 6px 10px;
  border-radius: 6px;
  border: 1px solid rgba(220, 38, 38, 0.3);
}
.mm-dialog .mh-config-editor {
  width: 100%;
  height: clamp(180px, 45vh, 340px);
  background: rgba(0, 0, 0, 0.4);
  color: #e4e8ee;
  border: 1px solid rgba(255, 255, 255, 0.12);
  border-radius: 8px;
  padding: 10px 12px;
  font-family: 'JetBrains Mono', 'Fira Code', 'Consolas', monospace;
  font-size: 12px;
  line-height: 1.7;
  resize: vertical;
  box-sizing: border-box;
  outline: none;
}
.mm-dialog .mh-config-editor:focus {
  border-color: rgba(125, 211, 252, 0.6);
  box-shadow: 0 0 0 2px rgba(125, 211, 252, 0.15);
}

/* Element Plus 表格暗色覆盖 */
.mm-dialog .el-table {
  background: transparent !important;
  color: rgba(255, 255, 255, 0.9);
  --el-table-bg-color: transparent;
  --el-table-tr-bg-color: transparent;
  --el-table-header-bg-color: rgba(255, 255, 255, 0.06);
  --el-table-row-hover-bg-color: rgba(255, 255, 255, 0.06);
  --el-table-border-color: rgba(255, 255, 255, 0.1);
  --el-table-text-color: rgba(255, 255, 255, 0.85);
  --el-table-header-text-color: rgba(255, 255, 255, 0.7);
}
.mm-dialog .el-table th.el-table__cell,
.mm-dialog .el-table td.el-table__cell {
  background: transparent !important;
  border-bottom-color: rgba(255, 255, 255, 0.08) !important;
}
.mm-dialog .el-table tr {
  background: transparent !important;
}
.mm-dialog .el-table--enable-row-hover .el-table__body tr:hover > td.el-table__cell {
  background: rgba(255, 255, 255, 0.06) !important;
}
.mm-dialog .el-table::before,
.mm-dialog .el-table::after,
.mm-dialog .el-table__inner-wrapper::before,
.mm-dialog .el-table__inner-wrapper::after {
  background: rgba(255, 255, 255, 0.1) !important;
}

/* 默认按钮（无 type）的玻璃风格 */
.mm-dialog .el-button {
  border-color: rgba(255, 255, 255, 0.25);
}
.mm-dialog .el-button:not(.el-button--primary):not(.el-button--success):not(.el-button--warning):not(.el-button--danger):not(.el-button--info) {
  background: rgba(255, 255, 255, 0.12);
  border-color: rgba(255, 255, 255, 0.25);
  color: rgba(255, 255, 255, 0.92);
}
.mm-dialog .el-button:not(.el-button--primary):not(.el-button--success):not(.el-button--warning):not(.el-button--danger):not(.el-button--info):hover {
  background: rgba(255, 255, 255, 0.22);
  border-color: rgba(255, 255, 255, 0.45);
  color: #ffffff;
}

/* divider - 弱化为细分隔线 + 小字标签 */
.mm-dialog .el-divider {
  background-color: rgba(255, 255, 255, 0.1);
  margin-top: 18px;
  margin-bottom: 10px;
}
.mm-dialog .el-divider__text {
  background-color: #2a5298;
  color: rgba(255, 255, 255, 0.55);
  padding: 0 10px;
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 1.5px;
}

/* switch 文字 */
.mm-dialog .el-switch__label {
  color: rgba(255, 255, 255, 0.5);
}
.mm-dialog .el-switch__label.is-active {
  color: #ffffff;
}

/* progress 文字 */
.mm-dialog .el-progress__text {
  color: rgba(255, 255, 255, 0.9) !important;
}
.mm-dialog .el-progress-bar__outer {
  background: rgba(255, 255, 255, 0.12);
}

/* tag 在深色背景下保持可读 */
.mm-dialog .el-tag {
  border-color: rgba(255, 255, 255, 0.18);
}

@media (max-width: 600px) {
  .mm-dialog .el-tabs__content { padding: 12px 10px; }
  .mm-dialog .mh-status-card,
  .mm-dialog .mh-install-version-card { padding: 12px; margin-bottom: 10px; }
  .mm-dialog .mh-info-grid { grid-template-columns: 1fr; gap: 6px; }
  .mm-dialog .mh-control-row { gap: 6px; }
}

/* 暗色系统模式 */
@media (prefers-color-scheme: dark) {
  .mm-dialog.el-dialog {
    background: linear-gradient(135deg, #0f172a 0%, #1e293b 60%, #334155 100%) !important;
    border-color: rgba(255, 255, 255, 0.1) !important;
  }
  .mm-dialog .el-divider__text {
    background-color: #1e293b;
  }
}

/* ============ 数据模式 Select 下拉面板 - 深色玻璃风格 ============ */
/* el-select 的 popper 会 teleport 到 body，必须在非 scoped 块里定位 */
.net-select-popper.el-popper {
  background: linear-gradient(135deg, #1e3c72 0%, #2a5298 60%, #3b82f6 100%) !important;
  border: 1px solid rgba(255, 255, 255, 0.25) !important;
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.4) !important;
  border-radius: 10px !important;
  padding: 0 !important;
}
.net-select-popper.el-popper .el-select-dropdown {
  background: transparent;
  border: none;
}
.net-select-popper.el-popper .el-select-dropdown__list {
  padding: 4px 0;
}
.net-select-popper.el-popper .el-select-dropdown__item {
  color: rgba(255, 255, 255, 0.85);
  font-size: 13px;
  height: 32px;
  line-height: 32px;
  padding: 0 14px;
  background: transparent;
  transition: background 0.15s ease, color 0.15s ease;
}
.net-select-popper.el-popper .el-select-dropdown__item.is-hovering,
.net-select-popper.el-popper .el-select-dropdown__item:hover {
  background: rgba(255, 255, 255, 0.12) !important;
  color: #ffffff !important;
}
.net-select-popper.el-popper .el-select-dropdown__item.is-selected,
.net-select-popper.el-popper .el-select-dropdown__item.selected {
  color: #7dd3fc !important;
  font-weight: 600 !important;
  background: rgba(255, 255, 255, 0.06) !important;
}
.net-select-popper.el-popper .el-select-dropdown__empty {
  color: rgba(255, 255, 255, 0.55);
  padding: 12px 0;
}
/* popper 小箭头 */
.net-select-popper.el-popper .el-popper__arrow::before {
  background: #2a5298 !important;
  border: 1px solid rgba(255, 255, 255, 0.25) !important;
}

@media (prefers-color-scheme: dark) {
  .net-select-popper.el-popper {
    background: linear-gradient(135deg, #0f172a 0%, #1e293b 60%, #334155 100%) !important;
  }
  .net-select-popper.el-popper .el-popper__arrow::before {
    background: #1e293b !important;
  }
}

.settings-panel {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.settings-section {
  border: 1px solid rgba(255, 255, 255, 0.12);
  border-radius: 8px;
  padding: 14px;
  background: rgba(255, 255, 255, 0.05);
}

.network-airplane-section {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
}

.network-airplane-copy {
  min-width: 0;
}

.settings-section-title {
  font-size: 14px;
  font-weight: 700;
  color: rgba(255, 255, 255, 0.92);
  display: flex;
  margin-bottom: 0px;
  margin-top: 5px;
}

.settings-small-title {
  font-size: 13px;
  font-weight: 700;
  color: rgba(255, 255, 255, 0.84);
  margin-bottom: 8px;
}

.settings-inline,
.settings-actions {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}

.network-mode-row {
  gap: 12px;
}

.wireless-dialog .network-mode-row .net-select {
  width: 96px;
  margin-top: 0;
}

.wireless-dialog .network-mode-row .net-select .el-select__wrapper {
  width: 96px;
  height: 26px;
  min-height: 26px;
  padding: 0 8px;
  font-size: 12px;
  border-radius: 7px;
}

.wireless-dialog .network-mode-row .net-select .el-select__selected-item {
  font-size: 12px;
}

.wireless-dialog .network-mode-row .network-mode-apply {
  width: 96px;
  height: 26px;
  padding: 0 12px;
  border-radius: 7px;
  font-size: 12px;
  font-weight: 800;
}

.wifi-tuning-grid {
  display: grid;
  grid-template-columns: minmax(190px, 0.8fr) minmax(260px, 1.4fr) minmax(140px, 0.7fr);
  gap: 12px;
  align-items: stretch;
}

.wifi-tuning-item {
  min-width: 0;
  display: flex;
  flex-direction: column;
  justify-content: center;
  gap: 10px;
  padding: 12px;
  border-radius: 8px;
  background: rgba(255, 255, 255, 0.06);
  border: 1px solid rgba(255, 255, 255, 0.1);
}

.wifi-tuning-item .settings-section-title,
.wifi-radio-card .settings-section-title {
  margin-bottom: 0;
}

.wifi-tuning-item .el-input {
  width: 100%;
}

.settings-title-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.settings-help-icon {
  flex: 0 0 auto;
  width: 18px;
  height: 18px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: 50%;
  color: #ffffff;
  border: 1px solid rgba(255, 255, 255, 0.45);
  background: rgba(255, 255, 255, 0.12);
  font-size: 12px;
  font-weight: 800;
  line-height: 1;
  cursor: help;
}

.wifi-value-pill {
  flex: 0 0 auto;
  min-width: 54px;
  padding: 3px 8px;
  border-radius: 999px;
  background: rgba(96, 165, 250, 0.18);
  color: #ffffff;
  font-size: 12px;
  font-weight: 800;
  text-align: center;
  border: 1px solid rgba(96, 165, 250, 0.35);
}

.settings-field-label {
  color: rgba(255, 255, 255, 0.9);
  font-size: 13px;
  font-weight: 700;
  white-space: nowrap;
}

.wifi-power-control {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.wifi-distance-options {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 8px;
}

.wifi-distance-option {
  min-width: 0;
  height: 46px;
  border: 1px solid rgba(255, 255, 255, 0.16);
  border-radius: 8px;
  background: rgba(255, 255, 255, 0.07);
  color: rgba(255, 255, 255, 0.76);
  cursor: pointer;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 2px;
  font-weight: 800;
  transition: background 0.16s ease, border-color 0.16s ease, color 0.16s ease;
}

.wifi-distance-option small {
  color: rgba(255, 255, 255, 0.5);
  font-size: 11px;
  font-weight: 700;
}

.wifi-distance-option:hover {
  border-color: rgba(96, 165, 250, 0.7);
  background: rgba(96, 165, 250, 0.14);
  color: #ffffff;
}

.wifi-distance-option.active {
  border-color: rgba(96, 165, 250, 0.95);
  background: linear-gradient(135deg, rgba(59, 130, 246, 0.95), rgba(14, 165, 233, 0.9));
  color: #ffffff;
}

.wifi-distance-option.active small {
  color: rgba(255, 255, 255, 0.86);
}

.wireless-dialog .settings-panel .el-switch__label {
  color: rgba(255, 255, 255, 0.5);
}

.wireless-dialog .settings-panel .el-switch__label.is-active {
  color: #ffffff;
}

.wireless-dialog .settings-panel .el-slider__runway {
  background: rgba(255, 255, 255, 0.18);
}

.wireless-dialog .settings-panel .el-slider__bar {
  background: #60a5fa;
}

.wireless-dialog .settings-panel .el-slider__button {
  border-color: #ffffff;
}

.wireless-dialog .settings-panel .el-slider {
  --el-slider-main-bg-color: #60a5fa;
  --el-slider-runway-bg-color: rgba(255, 255, 255, 0.18);
}

.settings-select {
  width: min(260px, 100%);
}

.band-checkbox-grid {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 12px;
}

.wireless-dialog .band-checkbox-grid .el-checkbox-button {
  margin: 0;
}

.wireless-dialog .band-checkbox-grid .el-checkbox-button__inner {
  min-width: 24px;
  height: 22px;
  padding: 0 10px;
  border-radius: 999px !important;
  border: 1px solid rgba(255, 255, 255, 0.18) !important;
  background: rgba(255, 255, 255, 0.07);
  color: rgba(255, 255, 255, 0.76);
  font-size: 10px;
  font-weight: 600;
  line-height: 20px;
  box-shadow: none !important;
}

.wireless-dialog .band-checkbox-grid .el-checkbox-button__inner:hover {
  border-color: rgba(96, 165, 250, 0.7) !important;
  color: #ffffff;
  background: rgba(96, 165, 250, 0.14);
}

.wireless-dialog .band-checkbox-grid .el-checkbox-button.is-checked .el-checkbox-button__inner {
  border-color: rgba(96, 165, 250, 0.95) !important;
  background: linear-gradient(135deg, rgba(59, 130, 246, 0.95), rgba(14, 165, 233, 0.9));
  color: #ffffff;
}

.wireless-dialog .band-checkbox-grid .el-checkbox-button:first-child .el-checkbox-button__inner,
.wireless-dialog .band-checkbox-grid .el-checkbox-button:last-child .el-checkbox-button__inner {
  border-radius: 999px !important;
}

.cell-lock-grid,
.wifi-settings-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.wifi-radio-card {
  display: flex;
  flex-direction: row;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
}

.wifi-card-control {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 10px;
  flex: 0 0 auto;
  flex-wrap: wrap;
}

.wifi-radio-subtitle {
  color: rgba(255, 255, 255, 0.56);
  font-size: 12px;
}

.wifi-setting-actions {
  margin-top: 2px;
  justify-content: flex-end;
}

.cell-lock-block {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.wireless-dialog .settings-panel .el-input__wrapper {
  background: rgba(10, 31, 68, 0.24);
  border: 1px solid rgba(255, 255, 255, 0.16);
  box-shadow: none;
}

.wireless-dialog .settings-panel .el-input__wrapper:hover {
  border-color: rgba(255, 255, 255, 0.34);
  box-shadow: none;
}

.wireless-dialog .settings-panel .el-input__wrapper.is-focus {
  border-color: rgba(96, 165, 250, 0.9);
  box-shadow: 0 0 0 1px rgba(96, 165, 250, 0.25);
}

.wireless-dialog .settings-panel .el-input__inner {
  color: rgba(255, 255, 255, 0.92);
}

.wireless-dialog .settings-panel .el-input__inner::placeholder {
  color: rgba(255, 255, 255, 0.45);
}

.wifi-settings-grid .settings-section {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

@media (max-width: 720px) {
  .wifi-tuning-grid,
  .cell-lock-grid,
  .wifi-settings-grid {
    grid-template-columns: 1fr;
  }

  .wifi-radio-card {
    align-items: flex-start;
    flex-direction: column;
  }

  .wifi-card-control,
  .wifi-setting-actions {
    width: 100%;
    justify-content: flex-start;
  }
}
</style>
