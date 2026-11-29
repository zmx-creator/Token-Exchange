<template>
  <div class="user-transactions">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>{{ userId ? `${userId}的交易记录` : '用户交易记录' }}</span>
          <div class="header-actions">
            <el-input
              v-model="searchUserId"
              placeholder="输入用户ID"
              style="width: 200px; margin-right: 10px;"
              @keyup.enter="loadUserTransactions"
            />
            <el-button type="primary" @click="loadUserTransactions" :loading="loading">
              查询
            </el-button>
            <el-button @click="resetSearch">
              重置
            </el-button>
          </div>
        </div>
      </template>

<!-- user information -->
      <div v-if="userInfo" class="user-info-summary">
        <el-descriptions :column="4" size="small" border>
          <el-descriptions-item label="用户ID">{{ userInfo.userId }}</el-descriptions-item>
          <el-descriptions-item label="权限">
            <el-tag size="small" :type="userInfo.authority === 'admin' ? 'danger' : 'primary'">
              {{ userInfo.authority === 'admin' ? '管理员' : '普通用户' }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="交易总数">{{ userInfo.totalTransactions }}</el-descriptions-item>
          <el-descriptions-item label="最后交易">{{ formatTime(userInfo.lastTransactionTime) }}</el-descriptions-item>
        </el-descriptions>
      </div>

      <div class="type-filter">
        <el-radio-group v-model="filterType" @change="filterTransactions">
          <el-radio-button label="all">全部</el-radio-button>
          <el-radio-button label="buy">买入</el-radio-button>
          <el-radio-button label="sell">卖出</el-radio-button>
          <el-radio-button label="transfer">转账</el-radio-button>
          <el-radio-button label="stake">提供流动性</el-radio-button>
          <el-radio-button label="unstake">移除流动性</el-radio-button>
        </el-radio-group>
      </div>

      <div class="transaction-list">
        <el-table
          :data="filteredTransactions"
          style="width: 100%"
          stripe
          v-loading="loading"
          @row-click="showTransactionDetail"
        >
          <el-table-column prop="txId" label="交易ID" width="220">
            <template #default="scope">
              <div class="tx-id-cell">
                <el-tooltip :content="scope.row.txId">
                  <span class="tx-id-text">{{ truncateHash(scope.row.txId) }}</span>
                </el-tooltip>
              </div>
            </template>
          </el-table-column>
          <el-table-column prop="type" label="类型" width="100">
            <template #default="scope">
              <el-tag :type="getTagType(scope.row.type)">
                {{ getTypeLabel(scope.row.type) }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column label="金额" width="150">
            <template #default="scope">
              <div class="amount-cell">
                <span class="amount-value">{{ formatNumber(getTransactionAmount(scope.row)) }}</span>
                <el-tag size="small" :type="getTokenTagType(scope.row.token)" style="margin-left: 5px;">
                  {{ getTokenLabel(scope.row.token) }}
                </el-tag>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="对方账户" width="150">
            <template #default="scope">
              <div v-if="scope.row.counterparty">
                <span>{{ scope.row.counterparty }}</span>
              </div>
              <div v-else>--</div>
            </template>
          </el-table-column>
          <el-table-column prop="price" label="价格" width="120">
            <template #default="scope">
              <span v-if="scope.row.price">
                {{ formatNumber(scope.row.price) }} TOK/QUN
              </span>
              <span v-else>--</span>
            </template>
          </el-table-column>
          <el-table-column prop="status" label="状态" width="100">
            <template #default="scope">
              <el-tag :type="scope.row.status === 'success' ? 'success' : 'danger'" size="small">
                {{ scope.row.status === 'success' ? '成功' : '失败' }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="timestamp" label="时间" width="180" sortable>
            <template #default="scope">
              {{ formatTime(scope.row.timestamp) }}
            </template>
          </el-table-column>
          <el-table-column label="操作" width="120" fixed="right">
            <template #default="scope">
              <el-button
                type="text"
                size="small"
                @click.stop="showTransactionDetail(scope.row)"
              >
                详情
              </el-button>
            </template>
          </el-table-column>
        </el-table>

<!-- pagination -->
        <div class="pagination" v-if="filteredTransactions.length > 0">
          <el-pagination
            v-model:current-page="currentPage"
            v-model:page-size="pageSize"
            :page-sizes="[10, 20, 50, 100]"
            layout="total, sizes, prev, pager, next, jumper"
            :total="totalTransactions"
            @size-change="handleSizeChange"
            @current-change="handleCurrentChange"
          />
        </div>

        <div v-else-if="!loading" class="empty-state">
          <el-empty :description="userId ? `${userId}暂无交易记录` : '请先输入用户ID查询'" />
        </div>
      </div>
    </el-card>

<!-- transaction detail dialog -->
    <el-dialog
      v-model="detailDialogVisible"
      :title="`交易详情`"
      width="70%"
      top="5vh"
    >
      <div v-if="selectedTransaction" class="transaction-detail">
        <el-descriptions :column="2" border>
          <el-descriptions-item label="交易ID">{{ selectedTransaction.txId }}</el-descriptions-item>
          <el-descriptions-item label="交易类型">
            <el-tag :type="getTagType(selectedTransaction.type)">
              {{ getTypeLabel(selectedTransaction.type) }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="用户">{{ userId }}</el-descriptions-item>
          <el-descriptions-item label="对方账户">{{ selectedTransaction.counterparty || '--' }}</el-descriptions-item>
          <el-descriptions-item label="金额">
            {{ formatNumber(getTransactionAmount(selectedTransaction)) }} {{ getTokenLabel(selectedTransaction.token) }}
          </el-descriptions-item>
          <el-descriptions-item label="价格">
            <span v-if="selectedTransaction.price">
              {{ formatNumber(selectedTransaction.price) }} TOK/QUN
            </span>
            <span v-else>--</span>
          </el-descriptions-item>
          <el-descriptions-item label="状态">
            <el-tag :type="selectedTransaction.status === 'success' ? 'success' : 'danger'">
              {{ selectedTransaction.status === 'success' ? '成功' : '失败' }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="交易时间">{{ formatTime(selectedTransaction.timestamp) }}</el-descriptions-item>
          <el-descriptions-item label="链码">{{ selectedTransaction.chaincodeId || '--' }}</el-descriptions-item>
          <el-descriptions-item label="函数">{{ selectedTransaction.function || '--' }}</el-descriptions-item>
          <el-descriptions-item label="区块高度">{{ selectedTransaction.blockNumber || '--' }}</el-descriptions-item>
        </el-descriptions>

        <div v-if="selectedTransaction.args && selectedTransaction.args.length > 0" class="tx-args">
          <h3>交易参数</h3>
          <el-table :data="selectedTransaction.args.map((arg, i) => ({ index: i + 1, value: arg }))" size="small">
            <el-table-column prop="index" label="参数序号" width="100" />
            <el-table-column prop="value" label="参数值" />
          </el-table>
        </div>

        <div class="raw-data">
          <h3>交易原始数据</h3>
          <el-card shadow="never" class="data-card">
            <pre>{{ JSON.stringify(selectedTransaction.rawData || selectedTransaction, null, 2) }}</pre>
          </el-card>
        </div>
      </div>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import fabricAPI from '@/api/fabric'

// user id
const userId = ref('')
const searchUserId = ref('')

// user information
const userInfo = ref(null)

const transactions = ref([])
const filteredTransactions = ref([])
const loading = ref(false)

const filterType = ref('all')

// pagination
const currentPage = ref(1)
const pageSize = ref(20)
const totalTransactions = ref(0)

const detailDialogVisible = ref(false)
const selectedTransaction = ref(null)

const checkUrlUserId = () => {
  const urlParams = new URLSearchParams(window.location.search)
  const urlUserId = urlParams.get('userId')
  if (urlUserId) {
    searchUserId.value = urlUserId
    userId.value = urlUserId
    loadUserTransactions()
  }
}

const loadUserTransactions = async () => {
  if (!searchUserId.value.trim()) {
    ElMessage.warning('请输入用户ID')
    return
  }

  userId.value = searchUserId.value.trim()
  loading.value = true

  try {
    const accountResponse = await fabricAPI.getUserAccount(userId.value)
    if (accountResponse.success) {
      const accountData = JSON.parse(accountResponse.data)
      userInfo.value = {
        userId: userId.value,
        authority: accountData.authority || 'user',
        totalTransactions: 0,
        lastTransactionTime: null
      }
    }

    const transactionTypes = ['transfer', 'swap', 'lp']
    const allTransactions = []

    for (const type of transactionTypes) {
      try {
        const response = await fabricAPI.searchTransactions(userId.value, type)
        if (response.success && response.data) {
          let txData
          try {
            txData = JSON.parse(response.data)
          } catch {
            txData = response.data
          }

          if (Array.isArray(txData)) {
            const processedTxs = txData.map(tx => ({
              ...tx,
              type: getTransactionType(tx),
              token: getTransactionToken(tx),
              counterparty: getTransactionCounterparty(tx, userId.value),
              amount: getTransactionAmountFromTx(tx),
              status: 'success',
              txId: tx.txId || tx.TxID || tx.TransactionID || tx.txID || '--',
              timestamp: tx.Time || tx.txTime || tx.timestamp || Date.now()
            }))
            allTransactions.push(...processedTxs)
          }
        }
      } catch (error) {
        console.error(`加载${type}类型交易失败:`, error)
      }
    }

    allTransactions.sort((a, b) => (b.timestamp || 0) - (a.timestamp || 0))

    transactions.value = allTransactions
    filteredTransactions.value = allTransactions

    if (userInfo.value) {
      userInfo.value.totalTransactions = allTransactions.length
      if (allTransactions.length > 0) {
        userInfo.value.lastTransactionTime = allTransactions[0].timestamp
      }
    }

    totalTransactions.value = allTransactions.length

    if (allTransactions.length === 0) {
      ElMessage.info('该用户暂无交易记录')
    } else {
      ElMessage.success(`加载了 ${allTransactions.length} 条交易记录`)
    }
  } catch (error) {
    console.error('加载用户交易记录失败:', error)
    ElMessage.error('加载失败: ' + error.message)
  } finally {
    loading.value = false
  }
}

// read the transaction type
const getTransactionType = (tx) => {
  if (tx.function) {
    const func = tx.function.toLowerCase()
    if (func.includes('buy')) return 'buy'
    if (func.includes('sell')) return 'sell'
    if (func.includes('transfer')) return 'transfer'
    if (func.includes('stake')) return 'stake'
    if (func.includes('unstake')) return 'unstake'
    if (func.includes('allowance')) return 'allowance'
  }
  return tx.type || 'unknown'
}

// read the traded token
const getTransactionToken = (tx) => {
  if (tx.token) return tx.token
  if (tx.args && tx.args.length >= 4) {
    return tx.args[3]
  }
  return 'unknown'
}

const getTransactionCounterparty = (tx, currentUserId) => {
  if (tx.to && tx.to !== currentUserId) return tx.to
  if (tx.from && tx.from !== currentUserId) return tx.from
  if (tx.args && tx.args.length >= 3) {
    const to = tx.args[1]
    if (to && to !== currentUserId) return to
  }
  return null
}

// read the amount
const getTransactionAmountFromTx = (tx) => {
  if (tx.amount) return tx.amount
  if (tx.args && tx.args.length >= 3) {
    return tx.args[2] || '0'
  }
  return '0'
}

const getTransactionAmount = (tx) => {
  return tx.amount || '0'
}

const filterTransactions = () => {
  if (filterType.value === 'all') {
    filteredTransactions.value = transactions.value
  } else {
    filteredTransactions.value = transactions.value.filter(tx =>
      tx.type === filterType.value
    )
  }
  currentPage.value = 1
  totalTransactions.value = filteredTransactions.value.length
}

// reset the search
const resetSearch = () => {
  searchUserId.value = ''
  userId.value = ''
  userInfo.value = null
  transactions.value = []
  filteredTransactions.value = []
  filterType.value = 'all'
  currentPage.value = 1
  totalTransactions.value = 0
}

// show the transaction detail
const showTransactionDetail = (transaction) => {
  selectedTransaction.value = transaction
  detailDialogVisible.value = true
}

const handleSizeChange = (size) => {
  pageSize.value = size
  currentPage.value = 1
}

const handleCurrentChange = (page) => {
  currentPage.value = page
}

// helpers
const formatNumber = (num) => {
  if (!num) return '0'
  const n = parseFloat(num)
  if (isNaN(n)) return num
  return n.toLocaleString('en-US', {
    minimumFractionDigits: 2,
    maximumFractionDigits: 6
  })
}

const formatTime = (timestamp) => {
  if (!timestamp) return '--'
  const date = new Date(Number(timestamp))
  return date.toLocaleString('zh-CN')
}

const truncateHash = (hash) => {
  if (!hash) return ''
  if (hash.length <= 20) return hash
  return `${hash.substring(0, 10)}...${hash.substring(hash.length - 10)}`
}

const getTagType = (type) => {
  const typeMap = {
    'buy': 'success',
    'sell': 'danger',
    'transfer': 'info',
    'stake': 'warning',
    'unstake': 'primary',
    'allowance': 'success'
  }
  return typeMap[type] || 'info'
}

const getTypeLabel = (type) => {
  const labelMap = {
    'buy': '买入',
    'sell': '卖出',
    'transfer': '转账',
    'stake': '提供流动性',
    'unstake': '移除流动性',
    'allowance': '授权'
  }
  return labelMap[type] || type
}

const getTokenTagType = (token) => {
  const typeMap = {
    'base token': 'success',
    'price token': 'warning',
    'lp token': 'info'
  }
  return typeMap[token] || 'info'
}

const getTokenLabel = (token) => {
  const labelMap = {
    'base token': 'QUN',
    'price token': 'TOK',
    'lp token': 'LP'
  }
  return labelMap[token] || token
}

onMounted(() => {
  checkUrlUserId()
})
</script>

<style scoped>
.user-transactions {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
}

.header-actions {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
}

.user-info-summary {
  margin-bottom: 20px;
}

.type-filter {
  margin-bottom: 20px;
}

.transaction-list {
  min-height: 400px;
}

.tx-id-cell {
  display: flex;
  align-items: center;
}

.tx-id-text {
  font-family: monospace;
  font-size: 12px;
  color: #409EFF;
  cursor: pointer;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.amount-cell {
  display: flex;
  align-items: center;
}

.amount-value {
  font-weight: bold;
}

.pagination {
  margin-top: 20px;
  display: flex;
  justify-content: center;
}

.empty-state {
  padding: 40px 0;
}

.transaction-detail {
  max-height: 70vh;
  overflow-y: auto;
}

.tx-args {
  margin-top: 20px;
}

.raw-data {
  margin-top: 20px;
}

.data-card {
  max-height: 300px;
  overflow-y: auto;
}

.data-card pre {
  margin: 0;
  font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
  font-size: 12px;
  line-height: 1.5;
  color: #409EFF;
  white-space: pre-wrap;
  word-wrap: break-word;
}
</style>
