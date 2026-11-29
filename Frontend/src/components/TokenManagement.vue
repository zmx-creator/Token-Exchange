<template>
  <div class="token-management">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>代币管理</span>
          <el-button type="primary" @click="initTokens" :loading="initializing">
            初始化代币
          </el-button>
        </div>
      </template>

      <div class="tokens-grid">
        <el-card class="token-card">
          <div class="token-header">
            <h3 class="token-name">BTC</h3>
            <el-tag type="success">ERC-20</el-tag>
          </div>
          <div class="token-info">
            <div class="info-item">
              <span class="info-label">符号:</span>
              <span class="info-value">BTC</span>
            </div>
            <div class="info-item">
              <span class="info-label">名称:</span>
              <span class="info-value">bitcoin</span>
            </div>
            <div class="info-item">
              <span class="info-label">小数位数:</span>
              <span class="info-value">2</span>
            </div>
            <div class="info-item">
              <span class="info-label">总供应量:</span>
              <span class="info-value">42000000</span>
            </div>
          </div>
        </el-card>

        <el-card class="token-card">
          <div class="token-header">
            <h3 class="token-name">ETH</h3>
            <el-tag type="success">ERC-20</el-tag>
          </div>
          <div class="token-info">
            <div class="info-item">
              <span class="info-label">符号:</span>
              <span class="info-value">ETH</span>
            </div>
            <div class="info-item">
              <span class="info-label">名称:</span>
              <span class="info-value">ethernum</span>
            </div>
            <div class="info-item">
              <span class="info-label">小数位数:</span>
              <span class="info-value">2</span>
            </div>
            <div class="info-item">
              <span class="info-label">总供应量:</span>
              <span class="info-value">42000000</span>
            </div>
          </div>
        </el-card>

        <el-card class="token-card">
          <div class="token-header">
            <h3 class="token-name">LP (流动性代币)</h3>
            <el-tag type="warning">LP Token</el-tag>
          </div>
          <div class="token-info">
            <div class="info-item">
              <span class="info-label">符号:</span>
              <span class="info-value">LP</span>
            </div>
            <div class="info-item">
              <span class="info-label">名称:</span>
              <span class="info-value">Liquidity Token</span>
            </div>
            <div class="info-item">
              <span class="info-label">小数位数:</span>
              <span class="info-value">2</span>
            </div>
            <div class="info-item">
              <span class="info-label">总供应量:</span>
              <span class="info-value">42000000</span>
            </div>
          </div>
        </el-card>
      </div>
    </el-card>
  </div>
</template>

<script>
import { ref } from 'vue'
import { ElMessage } from 'element-plus'

export default {
  name: 'TokenManagement',
  setup() {
    const initializing = ref(false)

    const initTokens = async () => {
      initializing.value = true
      try {
        await new Promise(resolve => setTimeout(resolve, 1000))
        ElMessage.success('代币初始化成功！')
      } catch (error) {
        ElMessage.error('初始化失败：' + error.message)
      } finally {
        initializing.value = false
      }
    }

    return {
      initializing,
      initTokens
    }
  }
}
</script>

<style scoped>
.token-management {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.tokens-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 20px;
  margin-bottom: 20px;
}

.token-card {
  height: 100%;
}

.token-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 15px;
}

.token-name {
  margin: 0;
  font-size: 18px;
}

.token-info {
  margin-bottom: 15px;
}

.info-item {
  display: flex;
  justify-content: space-between;
  margin-bottom: 8px;
  font-size: 14px;
}

.info-label {
  color: #909399;
}

.info-value {
  font-weight: 500;
}

.address {
  font-family: monospace;
  font-size: 12px;
  color: #409EFF;
  word-break: break-all;
}

.token-features {
  display: flex;
  flex-wrap: wrap;
  gap: 5px;
}
</style>
