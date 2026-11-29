<template>
  <div class="system">
    <el-card>
      <template #header>
        <span>系统管理</span>
      </template>

      <div class="status-section">
        <h3>区块链连接状态</h3>
        <div class="status-grid">
          <div class="status-item">
            <div class="status-label">Fabric SDK</div>
            <div class="status-value">
              <el-tag :type="sdkStatus === 'connected' ? 'success' : 'danger'">
                {{ sdkStatus === 'connected' ? '已连接' : '未连接' }}
              </el-tag>
            </div>
          </div>
          <div class="status-item">
            <div class="status-label">通道状态</div>
            <div class="status-value">
              <el-tag :type="channelStatus === 'active' ? 'success' : 'danger'">
                {{ channelStatus === 'active' ? '活跃' : '未激活' }}
              </el-tag>
            </div>
          </div>
          <div class="status-item">
            <div class="status-label">链码状态</div>
            <div class="status-value">
              <el-tag :type="chaincodeStatus === 'normal' ? 'success' : 'danger'">
                {{ chaincodeStatus === 'normal' ? '正常' : '异常' }}
              </el-tag>
            </div>
          </div>
        </div>
      </div>

      <div class="operations-section">
        <h3>系统操作</h3>
        <el-row :gutter="20">
          <el-col :span="6">
            <el-button
              type="primary"
              @click="testConnection"
              :loading="testingConnection"
              style="width: 100%;"
            >
              测试连接
            </el-button>
          </el-col>
          <el-col :span="6">
            <el-button
              type="success"
              @click="initSystem"
              :loading="initializing"
              style="width: 100%;"
            >
              初始化系统
            </el-button>
          </el-col>
          <el-col :span="6">
            <el-button
              type="warning"
              @click="checkStatus"
              :loading="checkingStatus"
              style="width: 100%;"
            >
              检查状态
            </el-button>
          </el-col>
          <el-col :span="6">
            <el-button
              type="info"
              @click="getSystemInfo"
              :loading="gettingInfo"
              style="width: 100%;"
            >
              系统信息
            </el-button>
          </el-col>
        </el-row>
      </div>

      <div class="chaincode-section">
        <div class="chaincode-header">
          <h3>链码管理</h3>
          <el-button size="small" @click="loadChaincodeConfig" :loading="loadingChaincodeConfig">
            <el-icon><Refresh /></el-icon>
            刷新
          </el-button>
        </div>
        <div v-if="loadingChaincodeConfig" class="loading-state">
          <el-icon class="is-loading"><Loading /></el-icon>
          <span>加载中...</span>
        </div>
        <el-descriptions v-else :column="2" border>
          <template v-for="(chaincode, index) in chaincodes" :key="index">
            <el-descriptions-item :label="chaincode.name + '链码'">
              <el-tag :type="chaincode.deployed ? 'success' : 'danger'">
                {{ chaincode.deployed ? '已部署' : '未部署' }}
              </el-tag>
            </el-descriptions-item>
            <el-descriptions-item label="版本">{{ chaincode.version }}</el-descriptions-item>
          </template>
          <el-descriptions-item label="通道名称">{{ channelInfo.name || 'mychannel' }}</el-descriptions-item>
          <el-descriptions-item label="组织">{{ channelInfo.organizations ? channelInfo.organizations.join(', ') : 'ExchangeMSP, LPMSP' }}</el-descriptions-item>
        </el-descriptions>
      </div>

      <div class="nodes-section">
        <div class="nodes-header">
          <h3>区块链节点信息</h3>
          <div class="nodes-stats">
            <el-tag type="primary">Orderer: {{ ordererCount }}/6</el-tag>
            <el-tag type="success">Peer: {{ peerCount }}/4</el-tag>
            <el-tag type="info">总计: {{ nodeCount }}/10</el-tag>
          </div>
        </div>
        <el-table :data="nodes" style="width: 100%" stripe>
          <el-table-column prop="name" label="节点名称" width="200" />
          <el-table-column prop="type" label="类型" width="100">
            <template #default="scope">
              <el-tag :type="scope.row.type === 'Orderer' ? 'primary' : 'success'" size="small">
                {{ scope.row.type }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="url" label="地址" />
          <el-table-column prop="status" label="连接状态" width="120">
            <template #default="scope">
              <el-tag :type="scope.row.status === 'connected' ? 'success' : 'danger'">
                {{ scope.row.status === 'connected' ? '已连接' : '未连接' }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="message" label="详细信息" />
        </el-table>
      </div>

      <div class="logs-section">
        <div class="logs-header">
          <h3>系统日志</h3>
          <el-button size="small" @click="clearLogs">清空日志</el-button>
        </div>
        <el-card shadow="never" class="logs-card">
          <pre class="logs-content">{{ logs }}</pre>
        </el-card>
      </div>
    </el-card>
  </div>
</template>

<script>
import { ref, computed, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { Refresh, Loading } from '@element-plus/icons-vue'
import fabricAPI from '@/api/fabric'
import axios from 'axios'

export default {
  name: 'System',
  setup() {
    const sdkStatus = ref('disconnected')
    const channelStatus = ref('inactive')
    const chaincodeStatus = ref('unknown')

    const testingConnection = ref(false)
    const initializing = ref(false)
    const checkingStatus = ref(false)
    const gettingInfo = ref(false)
    const loadingNodes = ref(false)
    const loadingChaincodeConfig = ref(false)

    const nodes = ref([])

    const chaincodes = ref([])
    const channelInfo = ref({
      name: 'mychannel',
      organizations: ['ExchangeMSP', 'LPMSP']
    })

    const logs = ref('等待系统操作...\n')

// computed properties
    const ordererCount = computed(() => {
      return nodes.value.filter(node => node.type === 'Orderer' && node.status === 'connected').length
    })

    const peerCount = computed(() => {
      return nodes.value.filter(node => node.type === 'Peer' && node.status === 'connected').length
    })

    const nodeCount = computed(() => {
      return nodes.value.filter(node => node.status === 'connected').length
    })

    const loadNodes = async () => {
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

        const nodeList = []

        peerList.forEach(peer => {
          const peerName = peer.name || peer
          const peerUrl = peer.url || peer
          nodeList.push({
            name: peerName,
            type: 'Peer',
            url: peerUrl,
            status: 'disconnected',
            message: '未测试'
          })
        })

        ordererList.forEach(orderer => {
          const ordererName = orderer.name || orderer
          const ordererUrl = orderer.url || orderer
          nodeList.push({
            name: ordererName,
            type: 'Orderer',
            url: ordererUrl,
            status: 'disconnected',
            message: '未测试'
          })
        })

        nodes.value = nodeList
        logs.value += `[${new Date().toLocaleString()}] 成功加载 ${nodeList.length} 个节点信息\n`
      } catch (error) {
        console.error('获取节点信息失败:', error)
        logs.value += `[${new Date().toLocaleString()}] 获取节点信息失败: ${error.message}\n`
        ElMessage.warning('获取节点信息失败，使用默认节点列表')
        nodes.value = [
          { name: 'orderer0.example.com', type: 'Orderer', url: 'grpc://localhost:6050', status: 'disconnected', message: '未测试' },
          { name: 'orderer1.example.com', type: 'Orderer', url: 'grpc://localhost:6051', status: 'disconnected', message: '未测试' },
          { name: 'orderer2.example.com', type: 'Orderer', url: 'grpc://localhost:6052', status: 'disconnected', message: '未测试' },
          { name: 'orderer3.example.com', type: 'Orderer', url: 'grpc://localhost:6053', status: 'disconnected', message: '未测试' },
          { name: 'orderer4.example.com', type: 'Orderer', url: 'grpc://localhost:6054', status: 'disconnected', message: '未测试' },
          { name: 'peer0.exchange.example.com', type: 'Peer', url: 'grpc://localhost:7051', status: 'disconnected', message: '未测试' },
          { name: 'peer1.exchange.example.com', type: 'Peer', url: 'grpc://localhost:7053', status: 'disconnected', message: '未测试' },
          { name: 'peer0.lp.example.com', type: 'Peer', url: 'grpc://localhost:7055', status: 'disconnected', message: '未测试' },
          { name: 'peer1.lp.example.com', type: 'Peer', url: 'grpc://localhost:7057', status: 'disconnected', message: '未测试' }
        ]
      } finally {
        loadingNodes.value = false
      }
    }

    const testNodeConnection = async (node) => {
      try {
        const response = await fabricAPI.getNodeLogs(node.name)
        if (response.success && response.data) {
          const nodeData = response.data
          const statusInfo = nodeData.statusInfo

          if (statusInfo && statusInfo.status === 'Online') {
            node.status = 'connected'
            node.message = statusInfo.connection || '连接正常'
          } else {
            node.status = 'disconnected'
            node.message = statusInfo?.connection || '节点离线'
          }
        } else {
          node.status = 'disconnected'
          node.message = '无法获取节点状态'
        }
      } catch (error) {
        node.status = 'disconnected'
        node.message = `检测失败: ${error.message}`
      }
    }

    const testConnection = async () => {
      testingConnection.value = true
      logs.value += `[${new Date().toLocaleString()}] 开始测试所有节点连接...\n`

      try {
        if (nodes.value.length === 0) {
          logs.value += `[${new Date().toLocaleString()}] 正在加载节点信息...\n`
          await loadNodes()
        }

        const response = await fabricAPI.testConnection()
        if (response.success) {
          sdkStatus.value = 'connected'
          ElMessage.success('后端连接测试成功！')
          logs.value += `[${new Date().toLocaleString()}] 后端连接测试成功\n`

          logs.value += `[${new Date().toLocaleString()}] 开始检测各个节点状态...\n`
          const testPromises = nodes.value.map(async (node) => {
            await testNodeConnection(node)
            logs.value += `[${new Date().toLocaleString()}] 节点 ${node.name}: ${node.status === 'connected' ? '已连接' : '未连接'}\n`
          })

          await Promise.all(testPromises)

          const chaincodeResponse = await fabricAPI.getChaincodeStatus()
          if (chaincodeResponse.success) {
            chaincodeStatus.value = 'normal'
            logs.value += `[${new Date().toLocaleString()}] 链码连接正常\n`
          } else {
            chaincodeStatus.value = 'abnormal'
            logs.value += `[${new Date().toLocaleString()}] 链码连接异常\n`
          }

          const blockchainResponse = await fabricAPI.getBlockchainInfo()
          if (blockchainResponse.success) {
            channelStatus.value = 'active'
            logs.value += `[${new Date().toLocaleString()}] 通道状态: 活跃\n`
          }

          logs.value += `[${new Date().toLocaleString()}] 连接测试完成，已连接 ${ordererCount.value}个Orderer, ${peerCount.value}个Peer\n`
        } else {
          sdkStatus.value = 'disconnected'
          ElMessage.error('连接测试失败：' + response.message)
          logs.value += `[${new Date().toLocaleString()}] 连接测试失败: ${response.message}\n`

          nodes.value.forEach(node => {
            node.status = 'disconnected'
            node.message = '后端连接失败'
          })
        }
      } catch (error) {
        ElMessage.error('连接测试失败：' + error.message)
        sdkStatus.value = 'disconnected'
        logs.value += `[${new Date().toLocaleString()}] 连接测试异常: ${error.message}\n`

        nodes.value.forEach(node => {
          node.status = 'disconnected'
          node.message = '网络连接异常'
        })
      } finally {
        testingConnection.value = false
      }
    }

    const initSystem = async () => {
      initializing.value = true
      logs.value += `[${new Date().toLocaleString()}] 开始初始化系统...\n`

      try {
// initialise tokens
        logs.value += `[${new Date().toLocaleString()}] 正在初始化代币...\n`
        const tokenResponse = await fabricAPI.initTokens()
        if (tokenResponse.success) {
          logs.value += `[${new Date().toLocaleString()}] 代币初始化成功\n`
        } else {
          logs.value += `[${new Date().toLocaleString()}] 代币初始化失败: ${tokenResponse.message}\n`
        }

// initialise the liquidity pool
        logs.value += `[${new Date().toLocaleString()}] 正在初始化流动性池...\n`
        const poolResponse = await fabricAPI.initLiquidityPool()
        if (poolResponse.success) {
          logs.value += `[${new Date().toLocaleString()}] 流动性池初始化成功\n`
          channelStatus.value = 'active'
        } else {
          logs.value += `[${new Date().toLocaleString()}] 流动性池初始化失败: ${poolResponse.message}\n`
        }

        ElMessage.success('系统初始化完成！')
        logs.value += `[${new Date().toLocaleString()}] 系统初始化完成\n`
      } catch (error) {
        ElMessage.error('系统初始化失败：' + error.message)
        logs.value += `[${new Date().toLocaleString()}] 系统初始化异常: ${error.message}\n`
      } finally {
        initializing.value = false
      }
    }

    const checkStatus = async () => {
      checkingStatus.value = true
      logs.value += `[${new Date().toLocaleString()}] 开始检查系统状态...\n`

      try {
// check the chaincode status
        const chaincodeResponse = await fabricAPI.getChaincodeStatus()
        if (chaincodeResponse.success) {
          chaincodeStatus.value = 'normal'
          logs.value += `[${new Date().toLocaleString()}] 链码状态: 正常\n`

          const blockchainResponse = await fabricAPI.getBlockchainInfo()
          if (blockchainResponse.success) {
            channelStatus.value = 'active'
            logs.value += `[${new Date().toLocaleString()}] 通道状态: 活跃\n`
            ElMessage.success('系统状态正常！')
          } else {
            channelStatus.value = 'inactive'
            logs.value += `[${new Date().toLocaleString()}] 通道状态: 不活跃\n`
            ElMessage.warning('通道状态异常')
          }
        } else {
          chaincodeStatus.value = 'abnormal'
          logs.value += `[${new Date().toLocaleString()}] 链码状态: 异常\n`
          ElMessage.warning('链码状态异常：' + chaincodeResponse.message)
        }
      } catch (error) {
        chaincodeStatus.value = 'abnormal'
        logs.value += `[${new Date().toLocaleString()}] 状态检查异常: ${error.message}\n`
        ElMessage.error('状态检查失败：' + error.message)
      } finally {
        checkingStatus.value = false
      }
    }

    const getSystemInfo = async () => {
      gettingInfo.value = true
      try {
        const response = await fabricAPI.getBlockchainInfo()
        if (response.success) {
          logs.value += `[${new Date().toLocaleString()}] 系统信息: ${response.data}\n`

// chaincode status
          const chaincodeResponse = await fabricAPI.getChaincodeStatus()
          logs.value += `[${new Date().toLocaleString()}] 链码状态: ${chaincodeResponse.data}\n`

          ElMessage.success('获取系统信息成功！')
        }
      } catch (error) {
        logs.value += `[${new Date().toLocaleString()}] 获取系统信息失败: ${error.message}\n`
        ElMessage.error('获取系统信息失败：' + error.message)
      } finally {
        gettingInfo.value = false
      }
    }

    const clearLogs = () => {
      logs.value = '日志已清空\n'
      logs.value += `[${new Date().toLocaleString()}] 系统日志初始化\n`
    }

    const loadChaincodeConfig = async () => {
      loadingChaincodeConfig.value = true
      try {
        const response = await fabricAPI.getChaincodeConfig()
        if (response.success && response.data) {
          chaincodes.value = response.data.chaincodes || []
          channelInfo.value = response.data.channel || {
            name: 'mychannel',
            organizations: ['ExchangeMSP', 'LPMSP']
          }
          logs.value += `[${new Date().toLocaleString()}] 链码配置信息加载成功\n`
        } else {
          logs.value += `[${new Date().toLocaleString()}] 链码配置信息加载失败: ${response.message}\n`
          ElMessage.warning('获取链码配置信息失败')
        }
      } catch (error) {
        console.error('获取链码配置信息失败:', error)
        logs.value += `[${new Date().toLocaleString()}] 链码配置信息加载异常: ${error.message}\n`
        ElMessage.error('获取链码配置信息失败')
      } finally {
        loadingChaincodeConfig.value = false
      }
    }

    onMounted(async () => {
      logs.value += `[${new Date().toLocaleString()}] 系统组件初始化\n`
      await Promise.all([
        loadNodes(),
        loadChaincodeConfig()
      ])
      setTimeout(() => {
        testConnection()
      }, 500)
    })

    return {
      sdkStatus,
      channelStatus,
      chaincodeStatus,
      testingConnection,
      initializing,
      checkingStatus,
      gettingInfo,
      loadingNodes,
      loadingChaincodeConfig,
      nodes,
      chaincodes,
      channelInfo,
      logs,
      ordererCount,
      peerCount,
      nodeCount,
      testConnection,
      initSystem,
      checkStatus,
      getSystemInfo,
      clearLogs,
      loadNodes,
      loadChaincodeConfig
    }
  }
}
</script>

<style scoped>
.system {
  padding: 20px;
}

.status-section,
.operations-section,
.chaincode-section,
.nodes-section,
.logs-section {
  margin-bottom: 30px;
}

.chaincode-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 15px;
}

.loading-state {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
  gap: 10px;
  color: #909399;
}

h3 {
  margin-bottom: 15px;
  color: #303133;
}

.status-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 20px;
}

.status-item {
  padding: 15px;
  background-color: #f5f7fa;
  border-radius: 4px;
}

.status-label {
  font-size: 14px;
  color: #909399;
  margin-bottom: 8px;
}

.nodes-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 15px;
}

.nodes-stats {
  display: flex;
  gap: 10px;
}

.logs-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 15px;
}

.logs-card {
  height: 300px;
  overflow: auto;
}

.logs-content {
  margin: 0;
  font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
  font-size: 12px;
  line-height: 1.5;
  color: #409EFF;
  white-space: pre-wrap;
  word-wrap: break-word;
}
</style>
