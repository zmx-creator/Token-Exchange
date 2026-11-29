<template>
  <div class="dashboard">
    <el-row :gutter="20">
      <el-col :span="24">
        <el-card class="welcome-card">
          <div class="welcome-header">
            <h1>量子区块链交易系统</h1>
            <div class="refresh-control">
              <el-button
                type="text"
                size="small"
                @click="refreshAllData"
                :loading="refreshing"
              >
                <el-icon><Refresh /></el-icon>
                刷新数据
              </el-button>
              <span class="last-update">最后更新: {{ lastUpdateTime }}</span>
            </div>
          </div>
          <p>量子区块链交易系统控制面板</p>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="20" class="stats-row">
<!-- system status -->
      <el-col :span="6">
        <el-card class="stat-card" @click="showNodeInfoModal">
          <div class="stat-content">
            <div class="stat-icon" :style="{ backgroundColor: connectionStatus.color }">
              <el-icon :size="30" :color="connectionStatus.iconColor">
                <Connection />
              </el-icon>
            </div>
            <div class="stat-info">
              <h3>区块链连接</h3>
              <p class="stat-value">{{ connectionStatus.text }}</p>
              <p class="stat-desc">{{ connectionStatus.desc }}</p>
            </div>
          </div>
        </el-card>
      </el-col>

      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon" style="background-color: #67C23A;">
              <el-icon :size="30" color="white">
                <Coin />
              </el-icon>
            </div>
            <div class="stat-info">
              <h3>代币总供应量</h3>
              <p class="stat-value" v-if="totalSupply.base > 0">{{ formatNumber(totalSupply.base) }} BTC</p>
              <p class="stat-value" v-else>未初始化</p>
              <p class="stat-desc" v-if="totalSupply.price > 0">{{ formatNumber(totalSupply.price) }} ETH</p>
              <p class="stat-desc" v-else>代币未初始化</p>
            </div>
          </div>
        </el-card>
      </el-col>

      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon" style="background-color: #F56C6C;">
              <el-icon :size="30" color="white">
                <DataLine />
              </el-icon>
            </div>
            <div class="stat-info">
              <h3>流动性池</h3>
              <p class="stat-value" v-if="liquidityPool.active">已激活</p>
              <p class="stat-value" v-else>未激活</p>
              <p class="stat-desc" v-if="liquidityPool.reserve">
                {{ formatNumber(liquidityPool.reserve.base) }} BTC / {{ formatNumber(liquidityPool.reserve.price) }} ETH
              </p>
              <p class="stat-desc" v-else>点击初始化</p>
            </div>
          </div>
        </el-card>
      </el-col>

<!-- system status -->
      <el-col :span="6">
        <el-card class="stat-card" @click="checkChaincodeStatus">
          <div class="stat-content">
            <div class="stat-icon" style="background-color: #E6A23C;">
              <el-icon :size="30" color="white">
                <Cpu />
              </el-icon>
            </div>
            <div class="stat-info">
              <h3>链码状态</h3>
              <p class="stat-value" v-if="chaincodeStatus.active">运行正常</p>
              <p class="stat-value" v-else style="color: #F56C6C;">异常</p>
              <p class="stat-desc">2个链码已部署</p>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="20">
      <el-col :span="24">
        <el-card class="quick-actions">
          <template #header>
            <span>快速操作</span>
            <el-tooltip content="系统初始化顺序：1.测试连接 2.初始化代币 3.初始化流动池" placement="top">
              <el-icon><InfoFilled /></el-icon>
            </el-tooltip>
          </template>
          <el-row :gutter="10">
            <el-col :span="4">
              <el-button
                type="primary"
                @click="testConnection"
                :loading="testingConnection"
                :disabled="initializingTokens || initializingPool"
                style="width: 100%;"
              >
                <el-icon><Connection /></el-icon>
                测试连接
              </el-button>
            </el-col>
            <el-col :span="4">
              <el-button
                type="success"
                @click="initTokens"
                :loading="initializingTokens"
                :disabled="!connectionStatus.connected || initializingPool"
                style="width: 100%;"
              >
                <el-icon><Coin /></el-icon>
                初始化代币
              </el-button>
            </el-col>
            <el-col :span="4">
              <el-button
                type="warning"
                @click="initLiquidityPool"
                :loading="initializingPool"
                :disabled="!connectionStatus.connected || initializingTokens"
                style="width: 100%;"
              >
                <el-icon><Watermelon /></el-icon>
                初始化流动池
              </el-button>
            </el-col>
            <el-col :span="4">
              <el-button
                type="info"
                @click="checkChaincodeStatus"
                :disabled="!connectionStatus.connected"
                style="width: 100%;"
              >
                <el-icon><Cpu /></el-icon>
                检查状态
              </el-button>
            </el-col>
            <el-col :span="4">
              <el-button
                type="success"
                @click="getBlockchainInfo"
                :loading="loadingBlockchainInfo"
                :disabled="!connectionStatus.connected"
                style="width: 100%;"
              >
                <el-icon><DataBoard /></el-icon>
                区块链信息
              </el-button>
            </el-col>
            <el-col :span="4">
              <el-button
                type="primary"
                @click="getTotalSupply"
                :loading="loadingTotalSupply"
                :disabled="!connectionStatus.connected"
                style="width: 100%;"
              >
                <el-icon><TrendCharts /></el-icon>
                查询供应量
              </el-button>
            </el-col>
          </el-row>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="20">
      <el-col :span="12">
        <el-card>
          <template #header>
            <span>区块链信息</span>
            <el-button type="text" @click="getBlockchainInfo" :loading="loadingBlockchainInfo">
              <el-icon><Refresh /></el-icon>
            </el-button>
          </template>
          <div v-if="blockchainInfo.data" class="blockchain-info">
            <el-descriptions :column="1" border size="small">
              <el-descriptions-item label="连接状态">
                <el-tag :type="blockchainInfo.success ? 'success' : 'danger'">
                  {{ blockchainInfo.success ? '已连接' : '未连接' }}
                </el-tag>
              </el-descriptions-item>
              <el-descriptions-item label="区块链信息">
                <div class="info-content">{{ blockchainInfo.data }}</div>
              </el-descriptions-item>
              <el-descriptions-item label="状态消息">
                {{ blockchainInfo.message || '无' }}
              </el-descriptions-item>
            </el-descriptions>
          </div>
          <div v-else class="empty-state">
            <el-empty description="未获取区块链信息" :image-size="80">
              <el-button type="primary" @click="getBlockchainInfo" :loading="loadingBlockchainInfo">
                获取信息
              </el-button>
            </el-empty>
          </div>
        </el-card>
      </el-col>

      <el-col :span="12">
        <el-card>
          <template #header>
            <span>流动池信息</span>
            <el-button type="text" @click="getLiquidityPoolInfo" :loading="loadingLiquidityPool">
              <el-icon><Refresh /></el-icon>
            </el-button>
          </template>
          <div v-if="liquidityPool.data" class="liquidity-pool-info">
            <el-descriptions :column="1" border size="small">
              <el-descriptions-item label="池地址">
                <el-tag size="small" type="info">{{ liquidityPool.data.Address || liquidityPool.data.address || '未设置' }}</el-tag>
              </el-descriptions-item>
              <el-descriptions-item label="基础代币储备">
                <el-tag size="small" type="success">{{ formatNumber(liquidityPool.data.TokenAReserve) }} BTC</el-tag>
              </el-descriptions-item>
              <el-descriptions-item label="价格代币储备">
                <el-tag size="small" type="warning">{{ formatNumber(liquidityPool.data.TokenBReserve) }} ETH</el-tag>
              </el-descriptions-item>
              <el-descriptions-item label="LP总供应">
                <el-tag size="small" type="primary">{{ formatNumber(liquidityPool.data.LpTotal) }} LP</el-tag>
              </el-descriptions-item>
              <el-descriptions-item label="当前价格">
                <el-tag size="small" type="info">1 BTC = {{ formatNumber(liquidityPool.data.newPrice) }} ETH</el-tag>
              </el-descriptions-item>
              <el-descriptions-item label="最后更新时间">
                {{ formatTime(liquidityPool.data.LastUpdateTime) }}
              </el-descriptions-item>
            </el-descriptions>
          </div>
          <div v-else class="empty-state">
            <el-empty description="流动池未初始化" :image-size="80">
              <el-button type="warning" @click="initLiquidityPool" :loading="initializingPool">
                初始化流动池
              </el-button>
            </el-empty>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <div v-if="showNodeModal" class="modal-overlay" @click="closeNodeModal">
      <div class="modal-content" @click.stop>
        <div class="modal-header">
          <h3>Peer&Orderer Nodes</h3>
          <button @click="closeNodeModal" class="close-btn">&times;</button>
        </div>
        <div class="modal-body">
          <div v-if="loadingNodes" class="loading-state">
            <el-icon class="is-loading"><Loading /></el-icon>
            <span>加载中...</span>
          </div>
          <div v-else>
            <table class="peer-table">
              <thead>
                <tr>
                  <th>Node Name</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="peer in peers" :key="peer" @click="showNodeDetails(peer)" class="clickable-row">
                  <td>{{ peer }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>
    </div>

    <div v-if="selectedNode" class="modal-overlay" @click="closeNodeDetails">
      <div class="modal-content" @click.stop>
        <div class="modal-header">
          <h3>Node Details - {{ selectedNode.nodeName }}</h3>
          <button @click="closeNodeDetails" class="close-btn">&times;</button>
        </div>
        <div class="modal-body">
          <div class="detail-item">
            <label>Node Name:</label>
            <span>{{ selectedNode.nodeName }}</span>
          </div>
          <div class="detail-item">
            <label>Node Type:</label>
            <span>{{ selectedNode.nodeType }}</span>
          </div>
          <div class="detail-item">
            <label>Node Address:</label>
            <span>{{ selectedNode.nodeUrl || 'N/A' }}</span>
          </div>
          <div class="detail-item">
            <label>Status:</label>
            <span>{{ selectedNode.statusInfo?.status || 'N/A' }}</span>
          </div>
          <div class="detail-item">
            <label>Last Active Time:</label>
            <span>{{ formatTimestamp(selectedNode.statusInfo?.lastSeen) }}</span>
          </div>
          <div class="detail-item">
            <label>Log Count:</label>
            <span>{{ selectedNode.logCount || 0 }}</span>
          </div>
          <div v-if="selectedNode.logs && selectedNode.logs.length > 0" class="detail-item">
            <label>Node Logs ({{ selectedNode.logCount }} lines):</label>
            <div class="logs-container">
              <div v-for="(log, index) in selectedNode.logs" :key="index" class="log-item">
                <div class="log-message">{{ log }}</div>
              </div>
            </div>
          </div>
          <div v-else class="detail-item">
            <label>Node Logs:</label>
            <div class="logs-container">
              <div class="log-item">
                <div class="log-message">No logs output</div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, computed } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  Connection, Refresh,
  InfoFilled, Coin, Watermelon,
  DataBoard, DataLine, TrendCharts, Cpu, Loading
} from '@element-plus/icons-vue'
import fabricAPI from '@/api/fabric'

const blockchainInfo = reactive({
  success: false,
  data: '',
  message: ''
})

const chaincodeStatus = reactive({
  active: false,
  data: ''
})

const liquidityPool = reactive({
  active: false,
  data: null,
  reserve: {
    base: 0,
    price: 0
  }
})

const tokens = reactive({
  base: null,
  price: null
})

const totalSupply = reactive({
  base: 0,
  price: 0
})

const connectionStatus = computed(() => {
  if (testingConnection.value) {
    return {
      text: '连接中...',
      desc: '正在测试区块链连接',
      color: '#E6A23C',
      iconColor: '#ffffff',
      connected: false
    }
  }

  if (blockchainInfo.success) {
    return {
      text: '已连接',
      desc: '区块链网络正常',
      color: '#67C23A',
      iconColor: '#ffffff',
      connected: true
    }
  } else {
    return {
      text: '未连接',
      desc: '点击测试连接',
      color: '#F56C6C',
      iconColor: '#ffffff',
      connected: false
    }
  }
})

const refreshing = ref(false)
const testingConnection = ref(false)
const initializingTokens = ref(false)
const initializingPool = ref(false)
const loadingBlockchainInfo = ref(false)
const loadingLiquidityPool = ref(false)
const loadingTokenInfo = ref(false)
const loadingTotalSupply = ref(false)

const showNodeModal = ref(false)
const loadingNodes = ref(false)
const peers = ref([])
const selectedNode = ref(null)

const lastUpdateTime = ref('')

// initialise
onMounted(() => {
  refreshAllData()
})

const refreshAllData = async () => {
  refreshing.value = true
  try {
    await Promise.all([
      testConnection(),
      getLiquidityPoolInfo(),
      getTokenInfo(),
      getTotalSupply(),
      checkChaincodeStatus()
    ])
    updateLastUpdateTime()
    ElMessage.success('数据刷新成功')
  } catch (error) {
    console.error('刷新数据失败:', error)
  } finally {
    refreshing.value = false
  }
}

// test the blockchain connection
const testConnection = async () => {
  testingConnection.value = true
  try {
    const response = await fabricAPI.testConnection()
    if (response.success) {
      blockchainInfo.success = true
      blockchainInfo.data = response.data
      blockchainInfo.message = response.message
      ElMessage.success('区块链连接测试成功')
    } else {
      blockchainInfo.success = false
      blockchainInfo.message = response.message
      ElMessage.error('连接测试失败: ' + response.message)
    }
  } catch (error) {
    blockchainInfo.success = false
    blockchainInfo.message = error.message || '连接失败'
    ElMessage.error('连接失败: ' + error.message)
  } finally {
    testingConnection.value = false
  }
}

// blockchain information
const getBlockchainInfo = async () => {
  loadingBlockchainInfo.value = true
  try {
    const response = await fabricAPI.getBlockchainInfo()
    if (response.success) {
      blockchainInfo.data = response.data
      blockchainInfo.message = response.message
    } else {
      ElMessage.warning('获取区块链信息失败: ' + response.message)
    }
  } catch (error) {
    ElMessage.error('获取区块链信息失败: ' + error.message)
  } finally {
    loadingBlockchainInfo.value = false
  }
}

// initialise tokens
const initTokens = async () => {
  try {
    await ElMessageBox.confirm(
      '确定要初始化代币吗？此操作将创建三种代币：BTC,ETH和流动性代币(LP)。',
      '初始化确认',
      {
        confirmButtonText: '确定初始化',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    initializingTokens.value = true
    const response = await fabricAPI.initTokens()

    if (response.success) {
      ElMessage.success('代币初始化成功！')
      await getTokenInfo()
      await getTotalSupply()
    } else {
      ElMessage.error('代币初始化失败: ' + response.message)
    }
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('初始化代币失败: ' + error.message)
    }
  } finally {
    initializingTokens.value = false
  }
}

// initialise the liquidity pool
const initLiquidityPool = async () => {
  try {
    await ElMessageBox.confirm(
      '确定要初始化流动性池吗？此操作将创建交易对并设置初始流动性。',
      '初始化确认',
      {
        confirmButtonText: '确定初始化',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    initializingPool.value = true
    const response = await fabricAPI.initLiquidityPool()

    if (response.success) {
      ElMessage.success('流动性池初始化成功！')
      await getLiquidityPoolInfo()
    } else {
      ElMessage.error('流动性池初始化失败: ' + response.message)
    }
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('初始化流动池失败: ' + error.message)
    }
  } finally {
    initializingPool.value = false
  }
}

// check the chaincode status
const checkChaincodeStatus = async () => {
  try {
    const response = await fabricAPI.getChaincodeStatus()
    if (response.success) {
      chaincodeStatus.active = true
      chaincodeStatus.data = response.data
      ElMessage.success('链码状态正常')
    } else {
      chaincodeStatus.active = false
      chaincodeStatus.data = response.message
      ElMessage.warning('链码状态异常: ' + response.message)
    }
  } catch (error) {
    chaincodeStatus.active = false
    ElMessage.error('检查链码状态失败: ' + error.message)
  }
}

// liquidity pool information
const getLiquidityPoolInfo = async () => {
  loadingLiquidityPool.value = true
  try {
    const poolAddress = 'Admin'
    const response = await fabricAPI.getLiquidityPool(poolAddress)

    if (response.success && response.data) {
      try {
        const poolData = JSON.parse(response.data)
        liquidityPool.data = poolData
        liquidityPool.active = true

        if (poolData.TokenAReserve && poolData.TokenBReserve) {
          liquidityPool.reserve.base = parseFloat(poolData.TokenAReserve) || 0
          liquidityPool.reserve.price = parseFloat(poolData.TokenBReserve) || 0
        }
      } catch (parseError) {
        liquidityPool.data = { address: poolAddress, info: response.data }
      }
    } else {
      liquidityPool.active = false
      liquidityPool.data = null
    }
  } catch (error) {
    console.error('获取流动池信息失败:', error)
    liquidityPool.active = false
  } finally {
    loadingLiquidityPool.value = false
  }
}

// token information
const getTokenInfo = async () => {
  loadingTokenInfo.value = true
  try {
    const TokenAResponse = await fabricAPI.getToken('TokenA')
    if (TokenAResponse.success && TokenAResponse.data) {
      try {
        tokens.base = JSON.parse(baseTokenResponse.data)
      } catch (e) {
        tokens.base = { TotalSupply: baseTokenResponse.data }
      }
    }

    const TokenBResponse = await fabricAPI.getToken('TokenB')
    if (TokenBResponse.success && TokenBResponse.data) {
      try {
        tokens.price = JSON.parse(priceTokenResponse.data)
      } catch (e) {
        tokens.price = { TotalSupply: priceTokenResponse.data }
      }
    }
  } catch (error) {
    console.error('获取代币信息失败:', error)
  } finally {
    loadingTokenInfo.value = false
  }
}

// total token supply
const getTotalSupply = async () => {
  loadingTotalSupply.value = true
  try {
    const TokenAResponse = await fabricAPI.getTotalSupply('TokenA')
    if (TokenAResponse.success && TokenAResponse.data) {
      try {
        const baseData = JSON.parse(TokenAResponse.data)
        totalSupply.base = parseFloat(baseData.totalSupply || baseData.TotalSupply) || 0
      } catch (e) {
        totalSupply.base = parseFloat(TokenAResponse.data) || 0
      }
    }

    const TokenBResponse = await fabricAPI.getTotalSupply('TokenB')
    if (TokenBResponse.success && TokenBResponse.data) {
      try {
        const priceData = JSON.parse(TokenBResponse.data)
        totalSupply.price = parseFloat(priceData.totalSupply || priceData.TotalSupply) || 0
      } catch (e) {
        totalSupply.price = parseFloat(TokenBResponse.data) || 0
      }
    }

    if (totalSupply.base > 0 || totalSupply.price > 0) {
      ElMessage.success('代币供应量查询成功')
    }
  } catch (error) {
    console.error('获取代币供应量失败:', error)
    ElMessage.error('获取代币供应量失败')
  } finally {
    loadingTotalSupply.value = false
  }
}

const calculatePrice = () => {
  if (!liquidityPool.data || !liquidityPool.data.TokenAReserve || !liquidityPool.data.TokenBReserve) {
    return '0'
  }

  try {
    const tokenAReserve = parseFloat(liquidityPool.data.TokenAReserve)
    const tokenBReserve = parseFloat(liquidityPool.data.tokenBReserve)

    if (tokenAReserve > 0) {
      return (tokenBReserve / tokenAReserve).toFixed(6)
    }
  } catch (error) {
    console.error('计算价格失败:', error)
  }

  return '0'
}

const formatNumber = (num) => {
  if (num === undefined || num === null) return '0'

  const number = parseFloat(num)
  if (isNaN(number)) {
    const match = String(num).match(/[\d.]+/)
    if (match) {
      return formatNumber(match[0])
    }
    return '0'
  }

  if (number >= 1000000) {
    return (number / 1000000).toFixed(2) + 'M'
  } else if (number >= 1000) {
    return (number / 1000).toFixed(2) + 'K'
  } else {
    return number.toLocaleString('zh-CN', {
      minimumFractionDigits: 0,
      maximumFractionDigits: 2
    })
  }
}

const formatTime = (timestamp) => {
  if (!timestamp) return '--'
  const date = new Date(Number(timestamp) * 1000)
  return date.toLocaleString('zh-CN')
}

const updateLastUpdateTime = () => {
  const now = new Date()
  lastUpdateTime.value = now.toLocaleString('zh-CN')
}

const showNodeInfoModal = async () => {
  showNodeModal.value = true
  loadingNodes.value = true
  try {
    const [peerRes, ordererRes] = await Promise.all([
      fabricAPI.getPeers(),
      fabricAPI.getOrderers()
    ])
    let peerList = []
    let ordererList = []

    if (peerRes.success && peerRes.data) {
      peerList = Array.isArray(peerRes.data) ? peerRes.data : (Array.isArray(peerRes.data.data) ? peerRes.data.data : [])
    }
    if (ordererRes.success && ordererRes.data) {
      ordererList = Array.isArray(ordererRes.data) ? ordererRes.data : (Array.isArray(ordererRes.data.data) ? ordererRes.data.data : [])
    }

    peers.value = [
      ...peerList.map(p => p.name || p),
      ...ordererList.map(o => o.name || o)
    ]
  } catch (error) {
    console.error('获取节点信息失败:', error)
    ElMessage.error('获取节点信息失败')
    peers.value = []
  } finally {
    loadingNodes.value = false
  }
}

const closeNodeModal = () => {
  showNodeModal.value = false
  peers.value = []
}

const showNodeDetails = async (nodeName) => {
  try {
    const response = await fabricAPI.getNodeLogs(nodeName)
    if (response.success) {
      selectedNode.value = response.data
    } else {
      console.error('获取节点日志失败:', response.message)
      ElMessage.error('获取节点日志失败: ' + response.message)
    }
  } catch (error) {
    console.error('获取节点日志失败:', error)
    ElMessage.error('获取节点日志失败')
  }
}

const closeNodeDetails = () => {
  selectedNode.value = null
}

const formatTimestamp = (timestamp) => {
  if (!timestamp) return 'N/A'
  try {
    const date = new Date(timestamp)
    return date.toLocaleString('zh-CN')
  } catch (e) {
    return timestamp
  }
}

</script>

<style scoped>
.dashboard {
  padding: 20px;
}

.welcome-card {
  margin-bottom: 20px;
}

.welcome-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 10px;
}

.welcome-header h1 {
  margin: 0;
  color: #409EFF;
  font-size: 24px;
}

.refresh-control {
  display: flex;
  align-items: center;
  gap: 10px;
}

.last-update {
  font-size: 12px;
  color: #909399;
}

.welcome-card p {
  margin: 0;
  color: #909399;
}

.stats-row {
  margin-bottom: 20px;
}

.stat-card {
  cursor: pointer;
  transition: all 0.3s;
  height: 120px;
}

.stat-card:hover {
  transform: translateY(-5px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
}

.stat-content {
  display: flex;
  align-items: center;
  height: 100%;
}

.stat-icon {
  width: 60px;
  height: 60px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-right: 20px;
  flex-shrink: 0;
}

.stat-info h3 {
  margin: 0 0 8px;
  font-size: 16px;
  color: #606266;
}

.stat-value {
  margin: 0 0 5px;
  font-size: 22px;
  font-weight: bold;
  color: #303133;
}

.stat-desc {
  margin: 0;
  font-size: 12px;
  color: #909399;
}

.quick-actions {
  margin-bottom: 20px;
}

.quick-actions .el-button {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 5px;
}

.empty-state {
  text-align: center;
  padding: 20px;
}

.blockchain-info .info-content,
.liquidity-pool-info .info-content {
  word-break: break-all;
  font-family: monospace;
  background: #f5f7fa;
  padding: 8px;
  border-radius: 4px;
  font-size: 12px;
}

.tokens-info {
  padding: 10px;
}

.token-card {
  border: 1px solid #ebeef5;
  border-radius: 8px;
  transition: all 0.3s;
}

.token-card:hover {
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.1);
}

.token-header {
  display: flex;
  align-items: center;
  margin-bottom: 15px;
  padding-bottom: 10px;
  border-bottom: 1px solid #ebeef5;
}

.token-name {
  margin-left: 10px;
  font-weight: bold;
  color: #303133;
}

.token-details {
  margin-top: 10px;
}

.el-card__header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background-color: rgba(0, 0, 0, 0.5);
  display: flex;
  justify-content: center;
  align-items: center;
  z-index: 1000;
}

.modal-content {
  background: white;
  border-radius: 8px;
  max-width: 700px;
  width: 100%;
  max-height: 80vh;
  overflow-y: auto;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.3);
}

.modal-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 20px;
  border-bottom: 1px solid #eee;
}

.modal-header h3 {
  margin: 0;
  color: #333;
}

.close-btn {
  background: none;
  border: none;
  font-size: 24px;
  cursor: pointer;
  color: #666;
}

.close-btn:hover {
  color: #333;
}

.modal-body {
  padding: 20px;
}

.loading-state {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 40px;
  gap: 10px;
}

.peer-table {
  width: 100%;
  border-collapse: collapse;
  background: white;
  border-radius: 8px;
  overflow: hidden;
  box-shadow: 0 2px 8px rgba(0,0,0,0.1);
}

.peer-table th,
.peer-table td {
  padding: 12px 8px;
  text-align: left;
  border-bottom: 1px solid #eee;
}

.peer-table th {
  background-color: #e6e6e6;
  font-weight: bold;
  color: #333;
}

.peer-table tr:hover {
  background-color: #f8f9fa;
}

.clickable-row {
  cursor: pointer;
  transition: background-color 0.2s;
}

.clickable-row:hover {
  background-color: #f0f7ff !important;
}

.detail-item {
  margin-bottom: 15px;
}

.detail-item label {
  font-weight: bold;
  color: #666;
  display: block;
  margin-bottom: 5px;
}

.detail-item span {
  color: #333;
  word-break: break-all;
}

.logs-container {
  margin-top: 10px;
  max-height: 300px;
  overflow-y: auto;
  border: 1px solid #eee;
  border-radius: 4px;
  padding: 10px;
}

.log-item {
  margin-bottom: 12px;
  padding: 8px;
  background-color: #f8f9fa;
  border-radius: 4px;
  border-left: 3px solid #2196F3;
}

.log-message {
  font-size: 13px;
  color: #333;
  line-height: 1.4;
}
</style>
