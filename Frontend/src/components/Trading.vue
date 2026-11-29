<template>
  <div class="trading">
    <el-row :gutter="20">
      <el-col :span="12">
        <el-card>
          <template #header>
            <span style="color: #67C23A;">
              <i class="el-icon-top-right"></i> 购买代币A (ETH → BTC)
            </span>
          </template>

          <el-form :model="buyTokenAForm" :rules="buyTokenARules" ref="buyTokenAFormRef" label-width="120px">
            <el-form-item label="用户ID" prop="user" required>
              <el-input
                v-model="buyTokenAForm.user"
                placeholder="输入用户ID"
                clearable
              />
            </el-form-item>

            <el-form-item label="购买BTC数量" prop="TokenAAmount" required>
              <el-input-number
                v-model="buyTokenAForm.TokenAAmount"
                placeholder="输入购买BTC数量"
                :min="0.01"
                :step="10"
                :precision="2"
                controls-position="right"
                style="width: 100%;"
                @change="calculateBuyTokenA"
              >
                <template #append>BTC</template>
              </el-input-number>
              <div class="balance-hint" v-if="buyTokenAForm.user">
                <el-button
                  type="text"
                  size="small"
                  @click="checkUserBalance(buyTokenAForm.user, 'buyTokenA')"
                  :loading="checkingBuyTokenABalance"
                >
                  检查ETH余额
                </el-button>
                <span v-if="userBuyTokenABalance" style="margin-left: 10px;">
                  可用ETH余额: {{ formatNumber(userBuyTokenABalance) }}
                </span>
              </div>
            </el-form-item>

            <el-form-item label="预计支付ETH" required>
              <el-input :value="estimatedBuyTokenAResult" readonly>
                <template #append>ETH</template>
              </el-input>
              <div class="price-hint">
                预计价格: {{ estimatedBuyTokenAPrice }} ETH/BTC
              </div>
            </el-form-item>

            <el-form-item>
              <el-button
                type="success"
                @click="buyTokenA"
                :loading="buyingTokenA"
                :disabled="!canBuyTokenA"
                style="width: 100%;"
              >
                确认购买BTC
              </el-button>
            </el-form-item>
          </el-form>
        </el-card>
      </el-col>

      <el-col :span="12">
        <el-card>
          <template #header>
            <span style="color: #F56C6C;">
              <i class="el-icon-bottom-left"></i> 购买代币B (BTC → ETH)
            </span>
          </template>

          <el-form :model="buyTokenBForm" :rules="buyTokenBRules" ref="buyTokenBFormRef" label-width="120px">
            <el-form-item label="用户ID" prop="user" required>
              <el-input
                v-model="buyTokenBForm.user"
                placeholder="输入用户ID"
                clearable
              />
            </el-form-item>

            <el-form-item label="购买ETH数量" prop="TokenBAmount" required>
              <el-input-number
                v-model="buyTokenBForm.TokenBAmount"
                placeholder="输入购买ETH数量"
                :min="0.01"
                :step="10"
                :precision="2"
                controls-position="right"
                style="width: 100%;"
                @change="calculateBuyTokenB"
              >
                <template #append>ETH</template>
              </el-input-number>
              <div class="balance-hint" v-if="buyTokenBForm.user">
                <el-button
                  type="text"
                  size="small"
                  @click="checkUserBalance(buyTokenBForm.user, 'buyTokenB')"
                  :loading="checkingBuyTokenBBalance"
                >
                  检查BTC余额
                </el-button>
                <span v-if="userBuyTokenBBalance" style="margin-left: 10px;">
                  可用BTC余额: {{ formatNumber(userBuyTokenBBalance) }}
                </span>
              </div>
            </el-form-item>

            <el-form-item label="预计支付BTC" required>
              <el-input :value="estimatedBuyTokenBResult" readonly>
                <template #append>BTC</template>
              </el-input>
              <div class="price-hint">
                预计价格: {{ estimatedBuyTokenBPrice }} BTC/ETH
              </div>
            </el-form-item>

            <el-form-item>
              <el-button
                type="danger"
                @click="buyTokenB"
                :loading="buyingTokenB"
                :disabled="!canBuyTokenB"
                style="width: 100%;"
              >
                确认购买ETH
              </el-button>
            </el-form-item>
          </el-form>
        </el-card>
      </el-col>
    </el-row>

    <el-card class="market-info">
      <template #header>
        <span>市场信息</span>
        <el-button type="text" @click="refreshMarketInfo" :loading="loadingMarket">
          <i class="el-icon-refresh"></i>
        </el-button>
      </template>
      <el-row :gutter="20">
        <el-col :span="4">
          <div class="market-stat">
            <div class="stat-label">交易对</div>
            <div class="stat-value">BTC/ETH</div>
          </div>
        </el-col>
        <el-col :span="4">
          <div class="market-stat">
            <div class="stat-label">当前价格</div>
            <div class="stat-value">{{ currentPrice }} ETH/BTC</div>
          </div>
        </el-col>
        <el-col :span="4">
          <div class="market-stat">
            <div class="stat-label">BTC储备</div>
            <div class="stat-value">{{ formatNumber(baseReserve) }}</div>
          </div>
        </el-col>
        <el-col :span="4">
          <div class="market-stat">
            <div class="stat-label">ETH储备</div>
            <div class="stat-value">{{ formatNumber(priceReserve) }}</div>
          </div>
        </el-col>
        <el-col :span="4">
          <div class="market-stat">
            <div class="stat-label">手续费率</div>
            <div class="stat-value">{{ feeRatePercent }}%</div>
          </div>
        </el-col>
        <el-col :span="4">
          <div class="market-stat">
            <div class="stat-label">最大滑点</div>
            <div class="stat-value">{{ maxSlippagePercent }}%</div>
          </div>
        </el-col>
      </el-row>
    </el-card>

  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import fabricAPI from '@/api/fabric'

// form references
const buyTokenAFormRef = ref()
const buyTokenBFormRef = ref()

const buyTokenAForm = reactive({
  user: '',
  TokenAAmount: ''
})

const buyTokenBForm = reactive({
  user: '',
  TokenBAmount: ''
})

// validation rules
const buyTokenARules = {
  user: [
    { required: true, message: '请输入用户ID', trigger: 'blur' },
    { min: 3, max: 20, message: '用户ID长度在3-20个字符', trigger: 'blur' }
  ],
  TokenAAmount: [
    { required: true, message: '请输入BTC数量', trigger: 'blur' },
    {
      validator: (rule, value, callback) => {
        if (!value || value <= 0) {
          callback(new Error('请输入大于0的数量'))
        } else {
          callback()
        }
      },
      trigger: 'blur'
    }
  ]
}

const buyTokenBRules = {
  user: [
    { required: true, message: '请输入用户ID', trigger: 'blur' },
    { min: 3, max: 20, message: '用户ID长度在3-20个字符', trigger: 'blur' }
  ],
  TokenBAmount: [
    { required: true, message: '请输入ETH数量', trigger: 'blur' },
    {
      validator: (rule, value, callback) => {
        if (!value || value <= 0) {
          callback(new Error('请输入大于0的数量'))
        } else {
          callback()
        }
      },
      trigger: 'blur'
    }
  ]
}

const userBuyTokenABalance = ref(0)
const userBuyTokenBBalance = ref(0)
const checkingBuyTokenABalance = ref(false)
const checkingBuyTokenBBalance = ref(false)

const currentPrice = ref('1.0')
const baseReserve = ref('12600000')
const priceReserve = ref('12600000')
const feeRate = ref('0.0003')
const maxSlippage = ref('0.01')
const loadingMarket = ref(false)

const recentTransactions = ref([])
const loadingTransactions = ref(false)

const buyingTokenA = ref(false)
const buyingTokenB = ref(false)

// computed properties
const canBuyTokenA = computed(() => {
  return buyTokenAForm.user && buyTokenAForm.TokenAAmount &&
         parseFloat(buyTokenAForm.TokenAAmount) > 0 &&
         !buyingTokenA.value
})

const canBuyTokenB = computed(() => {
  return buyTokenBForm.user && buyTokenBForm.TokenBAmount &&
         parseFloat(buyTokenBForm.TokenBAmount) > 0 &&
         !buyingTokenB.value
})

const feeRatePercent = computed(() => {
  return (parseFloat(feeRate.value) * 100).toFixed(4)
})

const maxSlippagePercent = computed(() => {
  return (parseFloat(maxSlippage.value) * 100).toFixed(2)
})

const estimatedBuyTokenAPrice = computed(() => {
  if (!buyTokenAForm.TokenAAmount || buyTokenAForm.TokenAAmount <= 0) {
    return '--'
  }
  try {
    const tokenAAmount = parseFloat(buyTokenAForm.TokenAAmount)
    const tokenAReserve = parseFloat(baseReserve.value)
    const tokenBReserve = parseFloat(priceReserve.value)
    const fee = parseFloat(feeRate.value)

// constant product invariant k = reserveA * reserveB
    const k = tokenAReserve * tokenBReserve

// reserve of token A after the trade
    const newTokenAReserve = tokenAReserve - tokenAAmount
    if (newTokenAReserve <= 0) {
      return '--'
    }

// reserve of token B after the trade
    const newTokenBReserve = k / newTokenAReserve

    const tokenBRequired = newTokenBReserve - tokenBReserve

// add the fee
    const tokenBRequiredWithFee = tokenBRequired * (1 + fee)

    const price = tokenBRequiredWithFee / tokenAAmount
    return formatNumber(price.toString())
  } catch {
    return '--'
  }
})

const estimatedBuyTokenAResult = computed(() => {
  if (!buyTokenAForm.TokenAAmount || buyTokenAForm.TokenAAmount <= 0) {
    return '--'
  }
  try {
    const tokenAAmount = parseFloat(buyTokenAForm.TokenAAmount)
    const tokenAReserve = parseFloat(baseReserve.value)
    const tokenBReserve = parseFloat(priceReserve.value)
    const fee = parseFloat(feeRate.value)

// constant product invariant k = reserveA * reserveB
    const k = tokenAReserve * tokenBReserve

// reserve of token A after the trade
    const newTokenAReserve = tokenAReserve - tokenAAmount
    if (newTokenAReserve <= 0) {
      return '--'
    }

// reserve of token B after the trade
    const newTokenBReserve = k / newTokenAReserve

    const tokenBRequired = newTokenBReserve - tokenBReserve

// add the fee
    const tokenBRequiredWithFee = tokenBRequired * (1 + fee)

    return formatNumber(tokenBRequiredWithFee.toString())
  } catch {
    return '--'
  }
})

const estimatedBuyTokenBPrice = computed(() => {
  if (!buyTokenBForm.TokenBAmount || buyTokenBForm.TokenBAmount <= 0) {
    return '--'
  }
  try {
    const tokenBAmount = parseFloat(buyTokenBForm.TokenBAmount)
    const tokenAReserve = parseFloat(baseReserve.value)
    const tokenBReserve = parseFloat(priceReserve.value)
    const fee = parseFloat(feeRate.value)

// constant product invariant k = reserveA * reserveB
    const k = tokenAReserve * tokenBReserve

// reserve of token B after the trade
    const newTokenBReserve = tokenBReserve - tokenBAmount
    if (newTokenBReserve <= 0) {
      return '--'
    }

// reserve of token A after the trade
    const newTokenAReserve = k / newTokenBReserve

    const tokenARequired = newTokenAReserve - tokenAReserve

// add the fee
    const tokenARequiredWithFee = tokenARequired * (1 + fee)

    const price = tokenARequiredWithFee / tokenBAmount
    return formatNumber(price.toString())
  } catch {
    return '--'
  }
})

const estimatedBuyTokenBResult = computed(() => {
  if (!buyTokenBForm.TokenBAmount || buyTokenBForm.TokenBAmount <= 0) {
    return '--'
  }
  try {
    const tokenBAmount = parseFloat(buyTokenBForm.TokenBAmount)
    const tokenAReserve = parseFloat(baseReserve.value)
    const tokenBReserve = parseFloat(priceReserve.value)
    const fee = parseFloat(feeRate.value)

// constant product invariant k = reserveA * reserveB
    const k = tokenAReserve * tokenBReserve

// reserve of token B after the trade
    const newTokenBReserve = tokenBReserve - tokenBAmount
    if (newTokenBReserve <= 0) {
      return '--'
    }

// reserve of token A after the trade
    const newTokenAReserve = k / newTokenBReserve

    const tokenARequired = newTokenAReserve - tokenAReserve

// add the fee
    const tokenARequiredWithFee = tokenARequired * (1 + fee)

    return formatNumber(tokenARequiredWithFee.toString())
  } catch {
    return '--'
  }
})

// methods
const calculateBuyTokenA = () => {
  if (buyTokenAFormRef.value) {
    buyTokenAFormRef.value.validateField('TokenAAmount')
  }
}

const calculateBuyTokenB = () => {
  if (buyTokenBFormRef.value) {
    buyTokenBFormRef.value.validateField('TokenBAmount')
  }
}

// check the user balance
// check the user balance
const checkUserBalance = async (userId, type) => {
  if (!userId) {
    ElMessage.warning('请输入用户ID')
    return
  }

  if (type === 'buyTokenA') {
    checkingBuyTokenABalance.value = true
  } else {
    checkingBuyTokenBBalance.value = true
  }

  try {
    const response = await fabricAPI.getAllUserBalances(userId)

    if (response.success) {
      let balances
      try {
        if (typeof response.data === 'string') {
          balances = JSON.parse(response.data)
        } else {
          balances = response.data
        }
      } catch (parseError) {
        console.warn('解析余额数据失败，尝试直接使用:', parseError)
        balances = response.data
      }

      console.log('用户余额数据:', balances)

      if (type === 'buyTokenA') {
        userBuyTokenABalance.value = parseFloat(balances['TokenB'] || balances['tokenB'] || 0)
        ElMessage.success(`ETH余额: ${formatNumber(userBuyTokenABalance.value)}`)
      } else {
        userBuyTokenBBalance.value = parseFloat(balances['TokenA'] || balances['tokenA'] || 0)
        ElMessage.success(`BTC余额: ${formatNumber(userBuyTokenBBalance.value)}`)
      }
    } else {
      ElMessage.warning('获取余额失败: ' + (response.message || '未知错误'))
      if (type === 'buyTokenA') {
        userBuyTokenABalance.value = 0
      } else {
        userBuyTokenBBalance.value = 0
      }
    }
  } catch (error) {
    console.error('检查余额失败:', error)
    ElMessage.error('检查余额失败: ' + (error.message || '网络错误'))

    if (type === 'buyTokenA') {
      userBuyTokenABalance.value = 0
    } else {
      userBuyTokenBBalance.value = 0
    }
  } finally {
    if (type === 'buyTokenA') {
      checkingBuyTokenABalance.value = false
    } else {
      checkingBuyTokenBBalance.value = false
    }
  }
}

const loadMarketInfo = async () => {
  loadingMarket.value = true
  try {
// liquidity pool information
    const poolResponse = await fabricAPI.getLiquidityPool('Admin')
    if (poolResponse.success && poolResponse.data) {
      let poolData
      try {
        poolData = JSON.parse(poolResponse.data)
      } catch {
        poolData = poolResponse.data
      }

      if (typeof poolData === 'object') {
        currentPrice.value = formatNumber(poolData.NewPrice || poolData.newPrice || '1.0')
        baseReserve.value = poolData.TokenAReserve || poolData.TokenAReserve || '12600000'
        priceReserve.value = poolData.TokenBReserve || poolData.TokenBReserve || '12600000'
        feeRate.value = poolData.FeeRate || poolData.feeRate || '0.0003'
        maxSlippage.value = poolData.MaxSlippage || poolData.maxslippage || '0.01'
      }
    } else {
      ElMessage.warning('获取市场信息失败: ' + poolResponse.message)
    }
  } catch (error) {
    console.error('加载市场信息失败:', error)
    ElMessage.error('加载市场信息失败: ' + error.message)
  } finally {
    loadingMarket.value = false
  }
}

const refreshMarketInfo = () => {
  loadMarketInfo()
}

const loadRecentTransactions = async () => {
  loadingTransactions.value = true
  try {
    const response = await fabricAPI.searchTransactions('Admin', 'swap')
    if (response.success && response.data) {
      let txData
      try {
        txData = JSON.parse(response.data)
      } catch {
        txData = response.data
      }

      if (Array.isArray(txData)) {
        recentTransactions.value = txData
          .map(tx => ({
            ...tx,
            type: tx.Type || tx.type || 'buyTokenA',
            user: tx.User || tx.user || 'unknown',
            tokenIn: tx.TokenIn || tx.tokenIn || 'TokenB',
            tokenOut: tx.TokenOut || tx.tokenOut || 'TokenA',
            amountIn: tx.AmountIn || tx.amountIn || '0',
            amountOut: tx.AmountOut || tx.amountOut || '0',
            price: tx.Price || tx.price || '1.0',
            feeRate: ((parseFloat(tx.FeeRate || tx.feeRate || '0.0003') * 100).toFixed(4)),
            slippage: ((parseFloat(tx.Slippage || tx.slippage || '0') * 100).toFixed(4)),
            time: tx.Time || tx.time || Date.now()
          }))
          .sort((a, b) => (b.time || 0) - (a.time || 0))
          .slice(0, 10)
      } else {
        recentTransactions.value = []
      }
    } else {
      recentTransactions.value = getMockTransactions()
    }
  } catch (error) {
    console.error('加载交易记录失败:', error)
    recentTransactions.value = getMockTransactions()
  } finally {
    loadingTransactions.value = false
  }
}

// mock transaction data
const getMockTransactions = () => {
  const now = Date.now()
  return [
  ]
}

const refreshRecentTransactions = () => {
  loadRecentTransactions()
}

const buyTokenA = async () => {
  if (!buyTokenAFormRef.value) return

  try {
    await buyTokenAFormRef.value.validate()
  } catch (error) {
    return
  }

  const estimatedETH = estimatedBuyTokenAResult.value
  if (estimatedETH === '--' || estimatedETH === '') {
    ElMessage.warning('请先计算预计支付金额')
    return
  }

  const requiredETH = parseFloat(estimatedETH.replace(/,/g, ''))

  if (userBuyTokenABalance.value === 0) {
    await checkUserBalance(buyTokenAForm.user, 'buyTokenA')
  }

  if (userBuyTokenABalance.value > 0 && requiredETH > userBuyTokenABalance.value) {
    ElMessage.warning(`ETH余额不足，需要: ${formatNumber(requiredETH)} ETH，当前: ${formatNumber(userBuyTokenABalance.value)} ETH`)
    return
  }

  buyingTokenA.value = true
  try {
    const response = await fabricAPI.buyTokenA({
      user: buyTokenAForm.user,
      TokenAAmount: buyTokenAForm.TokenAAmount.toString()
    })

    console.log('购买BTC响应:', response)

    if (response.success) {
      ElMessage.success('购买BTC成功！')

      refreshMarketInfo()
      refreshRecentTransactions()

// reset the form
      buyTokenAForm.TokenAAmount = ''

// reset the balance display
      userBuyTokenABalance.value = 0

// show the transaction detail
      showTransactionResult(response.data || '交易执行成功', '购买BTC')
    } else {
      ElMessage.error('购买BTC失败：' + response.message)
    }
  } catch (error) {
    console.error('购买BTC失败:', error)
    ElMessage.error('购买BTC失败：' + (error.message || '网络错误'))
  } finally {
    buyingTokenA.value = false
  }
}

const buyTokenB = async () => {
  if (!buyTokenBFormRef.value) return

  try {
    await buyTokenBFormRef.value.validate()
  } catch (error) {
    return
  }

  const estimatedBTC = estimatedBuyTokenBResult.value
  if (estimatedBTC === '--' || estimatedBTC === '') {
    ElMessage.warning('请先计算预计支付金额')
    return
  }

  const requiredBTC = parseFloat(estimatedBTC.replace(/,/g, ''))

  if (userBuyTokenBBalance.value === 0) {
    await checkUserBalance(buyTokenBForm.user, 'buyTokenB')
  }

  if (userBuyTokenBBalance.value > 0 && requiredBTC > userBuyTokenBBalance.value) {
    ElMessage.warning(`BTC余额不足，需要: ${formatNumber(requiredBTC)} BTC，当前: ${formatNumber(userBuyTokenBBalance.value)} BTC`)
    return
  }

  buyingTokenB.value = true
  try {
    const response = await fabricAPI.buyTokenB({
      user: buyTokenBForm.user,
      TokenBAmount: buyTokenBForm.TokenBAmount.toString()
    })

    console.log('购买ETH响应:', response)

    if (response.success) {
      ElMessage.success('购买ETH成功！')

      refreshMarketInfo()
      refreshRecentTransactions()

// reset the form
      buyTokenBForm.TokenBAmount = ''

// reset the balance display
      userBuyTokenBBalance.value = 0

// show the transaction detail
      showTransactionResult(response.data || '交易执行成功', '购买ETH')
    } else {
      ElMessage.error('购买ETH失败：' + response.message)
    }
  } catch (error) {
    console.error('购买ETH失败:', error)
    ElMessage.error('购买ETH失败：' + (error.message || '网络错误'))
  } finally {
    buyingTokenB.value = false
  }
}

const showTransactionResult = (result, type) => {
  ElMessageBox.alert(
    `<div style="text-align: left;">
      <p><strong>交易类型：</strong>${type}</p>
      <p><strong>交易结果：</strong>成功</p>
      <p><strong>交易详情：</strong></p>
      <pre style="background: #f5f5f5; padding: 10px; border-radius: 4px; max-height: 200px; overflow: auto;">${JSON.stringify(result, null, 2)}</pre>
    </div>`,
    '交易成功',
    {
      dangerouslyUseHTMLString: true,
      confirmButtonText: '确定',
      customClass: 'transaction-result-dialog'
    }
  )
}

// helpers
const formatNumber = (num) => {
  if (!num || num === '--') return '0'

  const strNum = num.toString().replace(/,/g, '')
  const n = parseFloat(strNum)
  if (isNaN(n)) return num

  if (n >= 1000) {
    return n.toLocaleString('en-US', {
      minimumFractionDigits: 2,
      maximumFractionDigits: 2
    })
  } else {
    return n.toLocaleString('en-US', {
      minimumFractionDigits: 4,
      maximumFractionDigits: 6
    })
  }
}

const formatTime = (timestamp) => {
  if (!timestamp) return '--'
  const date = new Date(Number(timestamp))
  return date.toLocaleString('zh-CN')
}

const watchUserBuyTokenAId = () => {
  if (buyTokenAForm.user && buyTokenAForm.user !== '') {
    userBuyTokenABalance.value = 0
  }
}

const watchUserBuyTokenBId = () => {
  if (buyTokenBForm.user && buyTokenBForm.user !== '') {
    userBuyTokenBBalance.value = 0
  }
}

// lifecycle
onMounted(() => {
  loadMarketInfo()
  loadRecentTransactions()
})
</script>

<style scoped>
.trading {
  padding: 20px;
}

.market-info {
  margin: 20px 0;
}

.market-stat {
  text-align: center;
  padding: 10px;
}

.stat-label {
  font-size: 12px;
  color: #909399;
  margin-bottom: 5px;
}

.stat-value {
  font-size: 18px;
  font-weight: bold;
  color: #303133;
}

.balance-hint {
  font-size: 12px;
  color: #909399;
  margin-top: 5px;
  display: flex;
  align-items: center;
}

.price-hint {
  font-size: 12px;
  color: #409EFF;
  margin-top: 5px;
}

.amount-cell {
  display: flex;
  align-items: center;
  gap: 10px;
}

.empty-state {
  padding: 40px 0;
  text-align: center;
}
</style>

<style>
.transaction-result-dialog .el-message-box__content {
  max-height: 400px;
  overflow-y: auto;
}
</style>
