<template>
  <div class="liquidity-pool">
    <el-card class="pool-info">
      <template #header>
        <span>流动性池信息</span>
        <el-button type="primary" size="small" @click="refreshPoolInfo" :loading="refreshing">
          刷新
        </el-button>
      </template>

      <div v-if="poolData">
        <el-descriptions :column="2" border>
          <el-descriptions-item label="池地址">{{ poolData.address }}</el-descriptions-item>
          <el-descriptions-item label="创建者">{{ poolData.creator }}</el-descriptions-item>
          <el-descriptions-item label="交易对">BTC / ETH</el-descriptions-item>
          <el-descriptions-item label="当前价格">
            {{ formatNumber(poolData.newPrice || poolData.NewPrice) }} ETH/BTC
          </el-descriptions-item>
          <el-descriptions-item label="BTC储备">
            {{ formatNumber(poolData.TokenAReserve || poolData.tokenAReserve) }}
          </el-descriptions-item>
          <el-descriptions-item label="ETH储备">
            {{ formatNumber(poolData.TokenBReserve || poolData.tokenBReserve) }}
          </el-descriptions-item>
          <el-descriptions-item label="LP总供应">
            {{ formatNumber(poolData.LpTotal || poolData.lpTotal) }}
          </el-descriptions-item>
          <el-descriptions-item label="手续费率">
            {{ formatPercentage(poolData.FeeRate || poolData.feeRate) }}
          </el-descriptions-item>
          <el-descriptions-item label="最大滑点">
            {{ formatPercentage(poolData.MaxSlippage || poolData.maxslippage) }}
          </el-descriptions-item>
          <el-descriptions-item label="最后更新">
            {{ formatTime(poolData.LastUpdateTime || poolData.lastUpdateTime) }}
          </el-descriptions-item>
        </el-descriptions>
      </div>
      <div v-else>
        <p class="empty-state">未找到流动性池信息</p>
      </div>
    </el-card>

    <el-row :gutter="20" style="margin-top: 20px;">
      <el-col :span="12">
        <el-card>
          <template #header>
            <span style="color: #67C23A;">
              <i class="el-icon-circle-plus-outline"></i> 提供流动性
            </span>
          </template>

          <el-form :model="stakeForm" label-width="120px">
            <el-form-item label="用户ID" required>
              <el-input v-model="stakeForm.user" placeholder="输入用户ID" />
            </el-form-item>
            <el-form-item label="BTC数量" required>
              <el-input v-model="stakeForm.tokenAAmount" placeholder="输入BTC数量" @input="calculateTokenBAndLP" />
            </el-form-item>
            <el-form-item label="ETH数量" required>
              <el-input v-model="stakeForm.requiredTokenBAmount" readonly placeholder="ETH数量" />
            </el-form-item>
            <el-form-item label="预计获得LP代币">
              <el-input v-model="stakeForm.estimatedLPTokens" readonly placeholder="自动计算的LP代币数量" />
            </el-form-item>
            <el-form-item>
              <el-button
                type="success"
                @click="stakeLiquidity"
                :loading="staking"
                style="width: 100%;"
              >
                提供流动性
              </el-button>
            </el-form-item>
          </el-form>
        </el-card>
      </el-col>

      <el-col :span="12">
        <el-card>
          <template #header>
            <span style="color: #F56C6C;">
              <i class="el-icon-remove-outline"></i> 移除流动性
            </span>
          </template>

          <el-form :model="unstakeForm" label-width="120px">
            <el-form-item label="用户ID" required>
              <el-input v-model="unstakeForm.user" placeholder="输入用户ID" />
            </el-form-item>
            <el-form-item label="LP代币数量" required>
              <el-input v-model="unstakeForm.lpTokenAmount" placeholder="输入要移除的LP代币数量" @input="calculateReturns" />
            </el-form-item>
            <el-form-item label="获得BTC数量">
              <el-input v-model="unstakeForm.tokenAReturn" readonly placeholder="自动计算的BTC数量" />
            </el-form-item>
            <el-form-item label="获得ETH数量">
              <el-input v-model="unstakeForm.tokenBReturn" readonly placeholder="自动计算的ETH数量" />
            </el-form-item>
            <el-form-item>
              <el-button
                type="danger"
                @click="unstakeLiquidity"
                :loading="unstaking"
                style="width: 100%;"
              >
                移除流动性
              </el-button>
            </el-form-item>
          </el-form>
        </el-card>
      </el-col>
    </el-row>

    <el-card style="margin-top: 20px;">
      <template #header>
        <span>流动性提供者</span>
      </template>

      <el-table :data="liquidityProviders" style="width: 100%" v-if="liquidityProviders.length > 0">
        <el-table-column prop="user" label="用户" width="200" />
        <el-table-column prop="lpTokens" label="LP代币数量" width="150" />
        <el-table-column prop="share" label="份额占比" width="120">
          <template #default="scope">
            {{ scope.row.share }}%
          </template>
        </el-table-column>
        <el-table-column prop="estimatedTokenA" label="估算BTC价值" width="150">
          <template #default="scope">
            {{ scope.row.estimatedTokenA }}
          </template>
        </el-table-column>
        <el-table-column prop="estimatedTokenB" label="估算ETF价值" width="150">
          <template #default="scope">
            {{ scope.row.estimatedTokenB }}
          </template>
        </el-table-column>
      </el-table>
      <div v-else class="empty-state">
        <p>暂无流动性提供者</p>
      </div>
    </el-card>
  </div>
</template>

<script>
import { ref, reactive, computed, watch } from 'vue'
import { ElMessage } from 'element-plus'
import fabricAPI from '@/api/fabric'

export default {
  name: 'LiquidityPool',
  setup() {
    const poolData = ref(null)
    const refreshing = ref(false)
    const staking = ref(false)
    const unstaking = ref(false)
    const liquidityProviders = ref([])

    const stakeForm = reactive({
      user: '',
      tokenAAmount: '',
      requiredTokenBAmount: '',
      estimatedLPTokens: ''
    })

    const unstakeForm = reactive({
      user: '',
      lpTokenAmount: '',
      tokenAReturn: '',
      tokenBReturn: ''
    })

    const formatNumber = (value) => {
      if (!value || value === '') return '0'
      const num = parseFloat(value)
      if (isNaN(num)) return value
      return num.toLocaleString('en-US', {
        minimumFractionDigits: 2,
        maximumFractionDigits: 2
      })
    }

    const formatPercentage = (value) => {
      if (!value) return '0%'
      const num = parseFloat(value) * 100
      if (isNaN(num)) return value
      return num.toFixed(2) + '%'
    }

    const calculateTokenBAndLP = () => {
      if (!poolData.value || !stakeForm.tokenAAmount) {
        stakeForm.requiredTokenBAmount = ''
        stakeForm.estimatedLPTokens = ''
        return
      }

      try {
        const tokenAAmount = parseFloat(stakeForm.tokenAAmount)
        if (isNaN(tokenAAmount) || tokenAAmount <= 0) {
          stakeForm.requiredTokenBAmount = ''
          stakeForm.estimatedLPTokens = ''
          return
        }

        const tokenAReserve = parseFloat(poolData.value.TokenAReserve || poolData.value.tokenAReserve || 0)
        const tokenBReserve = parseFloat(poolData.value.TokenBReserve || poolData.value.tokenBReserve || 0)
        const lpTotal = parseFloat(poolData.value.LpTotal || poolData.value.lpTotal || 0)

        if (tokenAReserve <= 0 || tokenBReserve <= 0 || lpTotal <= 0) {
          stakeForm.requiredTokenBAmount = ''
          stakeForm.estimatedLPTokens = ''
          return
        }

        // requiredTokenBAmount = tokenAAmount * priceRatio
        const priceRatio = tokenBReserve / tokenAReserve
        const requiredTokenBAmount = tokenAAmount * priceRatio

        // shareRatio = tokenAAmount / tokenAReserve
        // lpAmount = lpTotal * shareRatio
        const shareRatio = tokenAAmount / tokenAReserve
        const estimatedLPTokens = lpTotal * shareRatio

        stakeForm.requiredTokenBAmount = requiredTokenBAmount.toString()
        stakeForm.estimatedLPTokens = estimatedLPTokens.toString()
      } catch (error) {
        console.error('计算TokenB和LP代币失败:', error)
        stakeForm.requiredTokenBAmount = ''
        stakeForm.estimatedLPTokens = ''
      }
    }

    const calculateReturns = () => {
      if (!poolData.value || !unstakeForm.lpTokenAmount) {
        unstakeForm.tokenAReturn = ''
        unstakeForm.tokenBReturn = ''
        return
      }

      try {
        const lpTokenAmount = parseFloat(unstakeForm.lpTokenAmount)
        if (isNaN(lpTokenAmount) || lpTokenAmount <= 0) {
          unstakeForm.tokenAReturn = ''
          unstakeForm.tokenBReturn = ''
          return
        }

        const tokenAReserve = parseFloat(poolData.value.TokenAReserve || poolData.value.tokenAReserve || 0)
        const tokenBReserve = parseFloat(poolData.value.TokenBReserve || poolData.value.tokenBReserve || 0)
        const lpTotal = parseFloat(poolData.value.LpTotal || poolData.value.lpTotal || 0)

        if (lpTotal <= 0) {
          unstakeForm.tokenAReturn = ''
          unstakeForm.tokenBReturn = ''
          return
        }

        // share = lpTokenAmount / lpTotal
        const share = lpTokenAmount / lpTotal

        // tokenAReturn = tokenAReserve * share
        const tokenAReturn = tokenAReserve * share

        // tokenBReturn = tokenBReserve * share
        const tokenBReturn = tokenBReserve * share

        unstakeForm.tokenAReturn = tokenAReturn.toString()
        unstakeForm.tokenBReturn = tokenBReturn.toString()
      } catch (error) {
        console.error('计算返还代币失败:', error)
        unstakeForm.tokenAReturn = ''
        unstakeForm.tokenBReturn = ''
      }
    }

    const refreshPoolInfo = async () => {
      refreshing.value = true
      try {
        console.log('正在查询流动性池信息...')
        const poolAddress = 'Admin'
        const response = await fabricAPI.getLiquidityPool(poolAddress)
        console.log('API响应:', response)

        if (response.success && response.data) {
          try {
            let data = response.data
            if (typeof data === 'string') {
              try {
                data = JSON.parse(data)
              } catch (parseError) {
                console.warn('返回数据不是JSON格式:', data)
                poolData.value = { message: data }
                return
              }
            }

            poolData.value = data
            console.log('流动性池数据:', poolData.value)

            if (stakeForm.tokenAAmount) {
              calculateTokenBAndLP()
            }
            if (unstakeForm.lpTokenAmount) {
              calculateReturns()
            }

            updateLiquidityProviders()
          } catch (error) {
            console.error('解析池数据失败：', error)
            poolData.value = null
          }
        } else {
          console.error('查询失败:', response.message)
          poolData.value = null
          ElMessage.error('查询失败：' + (response.message || '未知错误'))
        }
      } catch (error) {
        console.error('请求失败：', error)
        ElMessage.error('获取流动性池信息失败：' + error.message)
      } finally {
        refreshing.value = false
      }
    }

    const stakeLiquidity = async () => {
      if (!stakeForm.user || !stakeForm.tokenAAmount) {
        ElMessage.warning('请填写用户ID和TokenA数量')
        return
      }

      if (isNaN(parseFloat(stakeForm.tokenAAmount)) || parseFloat(stakeForm.tokenAAmount) <= 0) {
        ElMessage.warning('请输入有效的TokenA数量')
        return
      }

      staking.value = true
      try {
        const args = [stakeForm.user, stakeForm.tokenAAmount]

        const response = await fabricAPI.stake({
            user: stakeForm.user,
            TokenAAmount: stakeForm.tokenAAmount,
        })

        if (response.success) {
          ElMessage.success('流动性提供成功！')
// refresh the pool information

          refreshPoolInfo()

// clear the form
          stakeForm.user = ''
          stakeForm.tokenAAmount = ''
          stakeForm.requiredTokenBAmount = ''
          stakeForm.estimatedLPTokens = ''
        } else {

          ElMessage.error('操作失败：' + response.message)
        }
      } catch (error) {
        console.error('提供流动性失败:', error)
        ElMessage.error('操作失败：' + error.message)
      } finally {
        staking.value = false
      }
    }

    const unstakeLiquidity = async () => {
      if (!unstakeForm.user || !unstakeForm.lpTokenAmount) {
        ElMessage.warning('请填写用户ID和LP代币数量')
        return
      }

      if (isNaN(parseFloat(unstakeForm.lpTokenAmount)) || parseFloat(unstakeForm.lpTokenAmount) <= 0) {
        ElMessage.warning('请输入有效的LP代币数量')
        return
      }

      unstaking.value = true
      try {
        const args = [unstakeForm.user, unstakeForm.lpTokenAmount]

        console.log('移除流动性请求参数:', args)
        const response = await fabricAPI.unstake({user:unstakeForm.user, value:unstakeForm.lpTokenAmount})
        console.log('移除流动性响应:', response)

        if (response.success) {
          ElMessage.success('流动性移除成功！')
// refresh the pool information
          refreshPoolInfo()
// clear the form
          unstakeForm.user = ''
          unstakeForm.lpTokenAmount = ''
          unstakeForm.tokenAReturn = ''
          unstakeForm.tokenBReturn = ''
        } else {
          ElMessage.error('操作失败：' + response.message)
        }
      } catch (error) {
        console.error('移除流动性失败:', error)
        ElMessage.error('操作失败：' + error.message)
      } finally {
        unstaking.value = false
      }
    }

    const updateLiquidityProviders = () => {
      if (!poolData.value) {
        liquidityProviders.value = []
        return
      }

      const providers = poolData.value.LiquidityProvider || poolData.value.liquidityProvider
      const lpTotal = parseFloat(poolData.value.LpTotal || poolData.value.lpTotal || 0)
      const tokenAReserve = parseFloat(poolData.value.TokenAReserve || poolData.value.tokenAReserve || 0)
      const tokenBReserve = parseFloat(poolData.value.TokenBReserve || poolData.value.tokenBReserve || 0)

      liquidityProviders.value = []

      if (providers && typeof providers === 'object') {
        Object.entries(providers).forEach(([user, lpTokens]) => {
          const lpNum = parseFloat(lpTokens) || 0
          const share = lpTotal > 0 ? ((lpNum / lpTotal) * 100).toFixed(2) : '0.00'
          const estimatedTokenA = lpTotal > 0 ? ((lpNum / lpTotal) * tokenAReserve).toFixed(2) : '0.00'
          const estimatedTokenB = lpTotal > 0 ? ((lpNum / lpTotal) * tokenBReserve).toFixed(2) : '0.00'

          liquidityProviders.value.push({
            user,
            lpTokens: lpNum.toFixed(2),
            share,
            estimatedTokenA,
            estimatedTokenB
          })
        })
      }

      if (liquidityProviders.value.length === 0 && poolData.value.creator) {
        liquidityProviders.value.push({
          user: poolData.value.creator,
          lpTokens: lpTotal.toFixed(2),
          share: '100.00',
          estimatedTokenA: tokenAReserve.toFixed(2),
          estimatedTokenB: tokenBReserve.toFixed(2)
        })
      }
    }

    const formatTime = (timestamp) => {
      if (!timestamp) return '--'
      const date = new Date(parseInt(timestamp) * 1000)
      return date.toLocaleString('zh-CN', {
        year: 'numeric',
        month: '2-digit',
        day: '2-digit',
        hour: '2-digit',
        minute: '2-digit',
        second: '2-digit'
      })
    }

    refreshPoolInfo()

    return {
      poolData,
      refreshing,
      staking,
      unstaking,
      stakeForm,
      unstakeForm,
      liquidityProviders,
      refreshPoolInfo,
      stakeLiquidity,
      unstakeLiquidity,
      calculateTokenBAndLP,
      calculateReturns,
      formatTime,
      formatNumber,
      formatPercentage
    }
  }
}
</script>

<style scoped>
.liquidity-pool {
  padding: 20px;
}

.pool-info .el-card__header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.empty-state {
  text-align: center;
  color: #909399;
  padding: 40px;
}
</style>
