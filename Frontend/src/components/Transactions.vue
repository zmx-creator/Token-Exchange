<template>
  <div class="transactions">
    <h1>交易历史</h1>

    <el-card>
      <div slot="header" class="card-header">
        <span>交易查询</span>
        <el-button type="primary" @click="searchTransactions" :loading="searching">
          查询
        </el-button>
      </div>

      <el-form :inline="true" class="query-form" :model="queryForm">
        <el-form-item label="用户ID">
          <el-input v-model="queryForm.user" placeholder="输入用户ID" clearable />
        </el-form-item>
        <el-form-item label="交易类型">
          <el-select v-model="queryForm.type" placeholder="选择交易类型" clearable>
            <el-option label="所有" value="all"></el-option>
            <el-option label="买入" value="buy"></el-option>
            <el-option label="卖出" value="sell"></el-option>
            <el-option label="提供流动性" value="stake"></el-option>
            <el-option label="移除流动性" value="unstake"></el-option>
            <el-option label="转账" value="transfer"></el-option>
            <el-option label="授权" value="allowance"></el-option>
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button @click="resetSearch">重置</el-button>
        </el-form-item>
      </el-form>

      <el-table :data="transactions" style="width: 100%" v-loading="searching">
        <el-table-column prop="txId" label="交易ID" width="200">
          <template #default="scope">
            <span class="tx-id">{{ scope.row.txId || scope.row.transactionId || '--' }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="type" label="类型" width="100">
          <template #default="scope">
            <el-tag :type="getTagType(scope.row.type)">
              {{ getTypeLabel(scope.row.originalType || scope.row.type) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="user" label="用户" width="150">
          <template #default="scope">
            {{ scope.row.user || scope.row.args?.[0] || '--' }}
          </template>
        </el-table-column>
        <el-table-column prop="amount" label="金额" width="120">
          <template #default="scope">
            {{ formatNumber(getTransactionAmount(scope.row)) }}
            <el-tag size="small" :type="getTokenTagType(getTransactionToken(scope.row))" style="margin-left: 5px;">
              {{ getTokenLabel(getTransactionToken(scope.row)) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="price" label="价格" width="120">
          <template #default="scope">
            <span v-if="scope.row.price || scope.row.Price">
              {{ formatNumber(scope.row.price || scope.row.Price) }} {{ getPriceUnit(scope.row) }}
            </span>
            <span v-else-if="scope.row.type === 'buy' || scope.row.type === 'sell'">
              {{ getTransactionPrice(scope.row) }}
            </span>
            <span v-else>--</span>
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="100">
          <template #default="scope">
            <el-tag :type="scope.row.status === 'success' ? 'success' : 'danger'">
              {{ scope.row.status === 'success' ? '成功' : '失败' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="timestamp" label="时间" width="180">
          <template #default="scope">
            {{ formatTime(scope.row.timestamp) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="120" fixed="right">
          <template #default="scope">
            <el-button
              type="text"
              size="small"
              @click="viewTransactionDetail(scope.row)"
            >
              详情
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <div v-if="transactions.length === 0 && !searching" class="empty-state">
        <el-empty description="暂无交易记录" />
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
          <el-descriptions-item label="交易ID" :span="2">
            <span class="tx-id-text">{{ selectedTransaction.txID || selectedTransaction.txId || selectedTransaction.transactionId || selectedTransaction.TransactionID || '--' }}</span>
          </el-descriptions-item>
          <el-descriptions-item label="交易类型">
            <el-tag :type="getTagType(selectedTransaction.type || selectedTransaction.TxType || selectedTransaction['stransaction-type'])">
              {{ getTypeLabel(selectedTransaction.originalType || selectedTransaction.type || selectedTransaction.Type || selectedTransaction.TxType || selectedTransaction['stransaction-type']) }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="状态">
            <el-tag :type="selectedTransaction.status === 'success' ? 'success' : 'danger'">
              {{ selectedTransaction.status === 'success' ? '成功' : '失败' }}
            </el-tag>
          </el-descriptions-item>

          <template v-if="isTransferType(selectedTransaction)">
            <el-descriptions-item label="转出方">
              {{ selectedTransaction.from || selectedTransaction.From || '--' }}
            </el-descriptions-item>
            <el-descriptions-item label="转入方">
              {{ selectedTransaction.to || selectedTransaction.To || '--' }}
            </el-descriptions-item>
            <el-descriptions-item label="金额">
              <span class="amount-text">
                {{ formatNumber(getTransactionAmount(selectedTransaction)) }}
              </span>
              <el-tag size="small" :type="getTokenTagType(getTransactionToken(selectedTransaction))" style="margin-left: 8px;">
                {{ getTokenLabel(getTransactionToken(selectedTransaction)) }}
              </el-tag>
            </el-descriptions-item>
            <el-descriptions-item label="代币类型">
              <el-tag :type="getTokenTagType(getTransactionToken(selectedTransaction))">
                {{ getTokenLabel(getTransactionToken(selectedTransaction)) }}
              </el-tag>
            </el-descriptions-item>
          </template>

          <template v-else-if="isAllowanceType(selectedTransaction)">
            <el-descriptions-item label="授权人">
              {{ selectedTransaction.from || selectedTransaction.From || selectedTransaction.owner || selectedTransaction.Owner || '--' }}
            </el-descriptions-item>
            <el-descriptions-item label="被授权人">
              {{ selectedTransaction.to || selectedTransaction.To || selectedTransaction.spender || selectedTransaction.Spender || '--' }}
            </el-descriptions-item>
            <el-descriptions-item label="授权金额">
              <span class="amount-text">
                {{ formatNumber(getTransactionAmount(selectedTransaction)) }}
              </span>
              <el-tag size="small" :type="getTokenTagType(getTransactionToken(selectedTransaction))" style="margin-left: 8px;">
                {{ getTokenLabel(getTransactionToken(selectedTransaction)) }}
              </el-tag>
            </el-descriptions-item>
            <el-descriptions-item label="代币类型">
              <el-tag :type="getTokenTagType(getTransactionToken(selectedTransaction))">
                {{ getTokenLabel(getTransactionToken(selectedTransaction)) }}
              </el-tag>
            </el-descriptions-item>
          </template>

          <template v-else-if="isBuyTransaction(selectedTransaction)">
            <el-descriptions-item label="用户">
              {{ selectedTransaction.user || selectedTransaction.User || selectedTransaction.args?.[0] || '--' }}
            </el-descriptions-item>
            <el-descriptions-item label="支付金额">
              <span class="amount-text">
                {{ formatNumber(selectedTransaction.amountIn || selectedTransaction.AmountIn || '0') }}
              </span>
              <el-tag size="small" :type="getTokenTagType(selectedTransaction.tokenIn || selectedTransaction.TokenIn)" style="margin-left: 8px;">
                {{ getTokenLabel(selectedTransaction.tokenIn || selectedTransaction.TokenIn) }}
              </el-tag>
            </el-descriptions-item>
            <el-descriptions-item label="获得金额">
              <span class="amount-text">
                {{ formatNumber(selectedTransaction.amountOut || selectedTransaction.AmountOut || '0') }}
              </span>
              <el-tag size="small" :type="getTokenTagType(selectedTransaction.tokenOut || selectedTransaction.TokenOut)" style="margin-left: 8px;">
                {{ getTokenLabel(selectedTransaction.tokenOut || selectedTransaction.TokenOut) }}
              </el-tag>
            </el-descriptions-item>
            <el-descriptions-item label="交易对">
              {{ selectedTransaction.pairAddress || selectedTransaction.PairAddress || '--' }}
            </el-descriptions-item>
            <el-descriptions-item label="成交价格" v-if="selectedTransaction.price || selectedTransaction.Price">
              {{ formatNumber(selectedTransaction.price || selectedTransaction.Price) }} {{ getPriceUnit(selectedTransaction) }}
            </el-descriptions-item>
            <el-descriptions-item label="滑点" v-if="selectedTransaction.slippage || selectedTransaction.Slippage">
              {{ formatNumber(selectedTransaction.slippage || selectedTransaction.Slippage) }}%
            </el-descriptions-item>
          </template>

          <template v-else>
            <el-descriptions-item label="用户">
              {{ selectedTransaction.user || selectedTransaction.User || selectedTransaction.args?.[0] || '--' }}
            </el-descriptions-item>
            <el-descriptions-item label="金额">
              <span class="amount-text">
                {{ formatNumber(getTransactionAmount(selectedTransaction)) }}
              </span>
              <el-tag size="small" :type="getTokenTagType(getTransactionToken(selectedTransaction))" style="margin-left: 8px;">
                {{ getTokenLabel(getTransactionToken(selectedTransaction)) }}
              </el-tag>
            </el-descriptions-item>
            <el-descriptions-item label="代币类型">
              <el-tag :type="getTokenTagType(getTransactionToken(selectedTransaction))">
                {{ getTokenLabel(getTransactionToken(selectedTransaction)) }}
              </el-tag>
            </el-descriptions-item>
          </template>

          <el-descriptions-item label="交易时间" :span="2">
            {{ formatTime(selectedTransaction.txTime || selectedTransaction.Time || selectedTransaction.timestamp) }}
          </el-descriptions-item>
        </el-descriptions>
      </div>
    </el-dialog>
  </div>
</template>

<script>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import fabricAPI from '@/api/fabric'

export default {
  name: 'Transactions',
  setup() {
    const queryForm = reactive({
      user: '',
      type: 'all'
    })

    const transactions = ref([])
    const searching = ref(false)
    const detailDialogVisible = ref(false)
    const selectedTransaction = ref(null)

    const checkUrlParams = () => {
      const urlParams = new URLSearchParams(window.location.search)
      const userId = urlParams.get('userId')
      if (userId) {
        queryForm.user = userId
        searchTransactions()
      }
    }

    const searchTransactions = async () => {
      searching.value = true
      try {
        let allTransactions = []

        if (queryForm.user) {
          const types = ['transfer', 'swap', 'lp']

          for (const type of types) {
            try {
              const response = await fabricAPI.searchTransactions(queryForm.user, type)
              if (response.success && response.data) {
                let txData
                try {
                  txData = JSON.parse(response.data)
                } catch {
                  txData = response.data
                }

                if (Array.isArray(txData)) {
                  const processedTxs = txData.map(tx => {
                    const originalType = tx.type || tx.Type || ''
                    const processedTx = {
                      ...tx,
                      originalType: originalType,
                      type: getTransactionType(tx),
                      token: getTransactionToken(tx),
                      amount: getTransactionAmount(tx),
                      user: queryForm.user,
                      status: 'success',
                      txId: tx.txID || tx.txId || tx.TransactionID || tx.transactionId || '--',
                      timestamp: tx.txTime || tx.Time || tx.timestamp || Date.now()
                    }
                    return processedTx
                  })
                  allTransactions.push(...processedTxs)
                }
              }
            } catch (error) {
              console.error(`加载${type}类型交易失败:`, error)
            }
          }
        } else {
          allTransactions = await getMockTransactions()
        }

        if (queryForm.type !== 'all') {
          allTransactions = allTransactions.filter(tx =>
            tx.type === queryForm.type
          )
        }

        allTransactions.sort((a, b) => (b.timestamp || 0) - (a.timestamp || 0))

        transactions.value = allTransactions

        if (allTransactions.length === 0) {
          ElMessage.info('未找到匹配的交易记录')
        } else {
          ElMessage.success(`找到 ${allTransactions.length} 条交易记录`)
        }
      } catch (error) {
        console.error('搜索交易失败:', error)
        ElMessage.error('搜索失败: ' + error.message)
      } finally {
        searching.value = false
      }
    }

    // read the transaction type
    const getTransactionType = (tx) => {
      if (tx.type) {
        const type = tx.type.toLowerCase()
        if (type === 'buytokena' || type === 'buytokenb') return 'buy'
        if (type === 'selltokena' || type === 'selltokenb') return 'sell'
        if (type === 'transfer' || type === 'transferfrom') return 'transfer'
        if (type === 'stake') return 'stake'
        if (type === 'unstake') return 'unstake'
        if (type === 'allowance') return 'allowance'
      }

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
      if (!tx) return 'unknown'

      const txType = tx.type || tx.Type || ''
      if (txType === 'buyTokenA' || txType === 'buyTokenB') {
        if (tx.tokenIn) return tx.tokenIn
        if (tx.TokenIn) return tx.TokenIn
      }

      if (tx['token-type']) return tx['token-type']  // field names returned by the chaincode
      if (tx.tokenType) return tx.tokenType
      if (tx.TokenType) return tx.TokenType
      if (tx.token) return tx.token
      if (tx.args && tx.args.length >= 4) {
        return tx.args[3]
      }
      return 'unknown'
    }

    // read the amount
    const getTransactionAmount = (tx) => {
      if (!tx) return '0'

      const txType = tx.type || tx.Type || ''
      if (txType === 'buyTokenA' || txType === 'buyTokenB') {
        if (tx.amountIn) return tx.amountIn
        if (tx.AmountIn) return tx.AmountIn
      }

      if (tx.amount) return tx.amount  // field names returned by the chaincode
      if (tx.Amount) return tx.Amount
      if (tx.args && tx.args.length >= 3) {
        return tx.args[2] || '0'
      }
      return '0'
    }

    const getPriceUnit = (tx) => {
      if (!tx) return '--'
      const txType = tx.type || tx.Type || ''

      if (txType === 'buyTokenA' || txType === 'buytokena') {
        return 'BTC/ETH'
      }
      if (txType === 'buyTokenB' || txType === 'buytokenb') {
        return 'ETH/BTC'
      }

      const tokenIn = tx.tokenIn || tx.TokenIn || ''
      const tokenOut = tx.tokenOut || tx.TokenOut || ''

      if (tokenIn === 'TokenB' && tokenOut === 'TokenA') {
        return 'BTC/ETH'
      }
      if (tokenIn === 'TokenA' && tokenOut === 'TokenB') {
        return 'ETH/BTC'
      }

      return 'BTC/ETH'
    }

    const getTransactionPrice = (tx) => {
      if (!tx) return '--'

      const price = tx.price || tx.Price
      if (price) {
        return formatNumber(price) + ' ' + getPriceUnit(tx)
      }

      if (tx.args && tx.args.length >= 2) {
        const amount = parseFloat(tx.args[1])
        if (amount > 0) {
          return '1.0 ' + getPriceUnit(tx)
        }
      }
      return '--'
    }

    // mock transaction data
    const getMockTransactions = async () => {
      const now = Date.now()
      return [

      ]
    }

    // reset the search
    const resetSearch = () => {
      queryForm.user = ''
      queryForm.type = 'all'
      transactions.value = []
    }

    const viewTransactionDetail = (transaction) => {
      selectedTransaction.value = transaction
      detailDialogVisible.value = true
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
      if (!type) return '未知'

      const typeLower = type.toLowerCase()

      const labelMap = {
        'buy': '买入',
        'buytokena': 'buy BTC',
        'buytokenb': 'buy ETH',
        'sell': '卖出',
        'selltokena': 'sell BTC',
        'selltokenb': 'sell ETH',
        'transfer': '转账',
        'transferfrom': '授权转账',
        'stake': '提供流动性',
        'unstake': '移除流动性',
        'allowance': '授权',
        'stransaction-type': '交易'
      }

      if (labelMap[typeLower]) {
        return labelMap[typeLower]
      }

      if (labelMap[type]) {
        return labelMap[type]
      }

      return type || '未知'
    }

    const getTokenTagType = (token) => {
      if (!token) return 'info'
      const typeMap = {
        'base token': 'success',
        'price token': 'warning',
        'lp token': 'info',
        'TokenA': 'success',
        'TokenB': 'warning',
        'tokenA': 'success',
        'tokenB': 'warning'
      }
      return typeMap[token] || 'info'
    }

    const getTokenLabel = (token) => {
      if (!token) return '--'
      const labelMap = {
        'base token': 'QUN',
        'price token': 'TOK',
        'lp token': 'LP',
        'TokenA': 'BTC',
        'TokenB': 'ETH',
        'tokenA': 'BTC',
        'tokenB': 'ETH',
        'lp token': 'LP Token'
      }
      return labelMap[token] || token
    }

    const isTransferType = (tx) => {
      if (!tx) return false
      const type = tx.type || tx.TxType || tx['stransaction-type'] || ''
      if (type === 'transfer' || type === 'transferFrom') {
        return true
      }
      if ((tx.from || tx.From) && (tx.to || tx.To)) {
        return true
      }
      return false
    }

    const isAllowanceType = (tx) => {
      if (!tx) return false
      const type = tx.type || tx.TxType || tx['stransaction-type'] || ''
      if (type === 'allowance') {
        return true
      }
      return false
    }

    const isBuyTransaction = (tx) => {
      if (!tx) return false
      const type = tx.type || tx.Type || ''
      return type === 'buyTokenA' || type === 'buyTokenB' || type === 'buytokena' || type === 'buytokenb'
    }

    onMounted(() => {
      checkUrlParams()
    })

    return {
      queryForm,
      transactions,
      searching,
      detailDialogVisible,
      selectedTransaction,
      searchTransactions,
      resetSearch,
      viewTransactionDetail,
      formatNumber,
      formatTime,
      getTagType,
      getTypeLabel,
      getTokenTagType,
      getTokenLabel,
      getTransactionAmount,
      getTransactionToken,
      getTransactionPrice,
      getPriceUnit,
      isTransferType,
      isAllowanceType,
      isBuyTransaction
    }
  }
}
</script>

<style scoped>
.transactions {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.query-form {
  margin-bottom: 20px;
}

.tx-id {
  font-family: monospace;
  font-size: 12px;
  color: #409EFF;
}

.empty-state {
  padding: 40px 0;
  text-align: center;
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

.tx-id-text {
  font-family: monospace;
  font-size: 13px;
  color: #409EFF;
  word-break: break-all;
}

.amount-text {
  font-size: 16px;
  font-weight: bold;
  color: #303133;
}
</style>
