<template>
  <div class="user-search">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>用户搜索</span>
        </div>
      </template>

      <el-form :model="searchForm" :inline="true" @submit.prevent="searchUser">
        <el-form-item label="用户ID">
          <el-input
            v-model="searchForm.userId"
            placeholder="输入用户ID"
            clearable
            @keyup.enter="searchUser"
          />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="searchUser" :loading="searching">
            搜索
          </el-button>
        </el-form-item>
        <el-form-item>
          <el-button @click="resetSearch">
            重置
          </el-button>
        </el-form-item>
      </el-form>

      <div v-if="searchResult" class="search-result">
        <el-descriptions :column="2" border title="用户信息">
          <el-descriptions-item label="用户ID">{{ searchResult.userId }}</el-descriptions-item>
          <el-descriptions-item label="权限">
            <el-tag :type="searchResult.authority === 'admin' ? 'danger' : 'primary'">
              {{ searchResult.authority === 'admin' ? '管理员' : '普通用户' }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="基础代币余额">
            <div class="balance-item">
              <span class="balance-amount">{{ formatNumber(searchResult.balances?.['base token'] || '0') }}</span>
              <el-tag size="small" type="success">QUN</el-tag>
            </div>
          </el-descriptions-item>
          <el-descriptions-item label="价格代币余额">
            <div class="balance-item">
              <span class="balance-amount">{{ formatNumber(searchResult.balances?.['price token'] || '0') }}</span>
              <el-tag size="small" type="warning">TOK</el-tag>
            </div>
          </el-descriptions-item>
          <el-descriptions-item label="LP代币余额">
            <div class="balance-item">
              <span class="balance-amount">{{ formatNumber(searchResult.balances?.['lp token'] || '0') }}</span>
              <el-tag size="small" type="info">LP</el-tag>
            </div>
          </el-descriptions-item>
          <el-descriptions-item label="创建时间">
            {{ formatTime(searchResult.createdAt) }}
          </el-descriptions-item>
        </el-descriptions>

        <div class="user-actions">
          <el-button type="success" @click="startTransaction(searchResult.userId)">
            发起交易
          </el-button>
          <el-button type="info" @click="viewTransactionHistory(searchResult.userId)">
            查看交易记录
          </el-button>
        </div>
      </div>

      <div v-else-if="searchAttempted" class="empty-result">
        <el-empty description="未找到用户" />
      </div>

      <div v-if="recentSearches.length > 0" class="recent-searches">
        <h3>最近搜索</h3>
        <div class="recent-users">
          <el-tag
            v-for="user in recentSearches"
            :key="user.userId"
            class="recent-user-tag"
            @click="selectRecentUser(user)"
          >
            {{ user.userId }}
          </el-tag>
        </div>
      </div>
    </el-card>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { useRouter } from 'vue-router'
import fabricAPI from '@/api/fabric'

const router = useRouter()

const searchForm = reactive({
  userId: ''
})

const searchResult = ref(null)
const searching = ref(false)
const searchAttempted = ref(false)

const recentSearches = ref([])

const loadRecentSearches = () => {
  const saved = localStorage.getItem('recentUserSearches')
  if (saved) {
    try {
      recentSearches.value = JSON.parse(saved)
    } catch (e) {
      recentSearches.value = []
    }
  }
}

const saveRecentSearch = (user) => {
  const existingIndex = recentSearches.value.findIndex(u => u.userId === user.userId)
  if (existingIndex >= 0) {
    recentSearches.value.splice(existingIndex, 1)
  }

  recentSearches.value.unshift({
    userId: user.userId,
    authority: user.authority,
    createdAt: Date.now()
  })

  recentSearches.value = recentSearches.value.slice(0, 10)

  localStorage.setItem('recentUserSearches', JSON.stringify(recentSearches.value))
}

const searchUser = async () => {
  if (!searchForm.userId.trim()) {
    ElMessage.warning('请输入用户ID')
    return
  }

  searching.value = true
  try {
    const [accountResponse, balancesResponse] = await Promise.all([
      fabricAPI.getUserAccount(searchForm.userId),
      fabricAPI.getAllUserBalances(searchForm.userId)
    ])

    if (accountResponse.success) {
      const accountData = JSON.parse(accountResponse.data)
      const userData = {
        userId: searchForm.userId,
        authority: accountData.authority || 'user',
        createdAt: accountData.createdAt || Date.now()
      }

      if (balancesResponse.success) {
        userData.balances = JSON.parse(balancesResponse.data)
      } else {
        userData.balances = {
          'base token': '0',
          'price token': '0',
          'lp token': '0'
        }
      }

      searchResult.value = userData
      saveRecentSearch(userData)
      ElMessage.success('用户信息加载成功')
    } else {
      searchResult.value = null
      ElMessage.warning('用户不存在')
    }
  } catch (error) {
    console.error('搜索用户失败:', error)
    ElMessage.error('搜索用户失败: ' + error.message)
  } finally {
    searchAttempted.value = true
    searching.value = false
  }
}

// reset the search
const resetSearch = () => {
  searchForm.userId = ''
  searchResult.value = null
  searchAttempted.value = false
}

const selectRecentUser = (user) => {
  searchForm.userId = user.userId
  searchUser()
}

const startTransaction = (userId) => {
  router.push({
    path: '/trading',
    query: { userId }
  })
}

const viewTransactionHistory = (userId) => {
  router.push({
    path: '/transactions',
    query: { userId }
  })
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

onMounted(() => {
  loadRecentSearches()
})
</script>

<style scoped>
.user-search {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.search-result {
  margin-top: 20px;
}

.balance-item {
  display: flex;
  align-items: center;
  gap: 10px;
}

.balance-amount {
  font-weight: bold;
  font-size: 16px;
}

.user-actions {
  margin-top: 20px;
  display: flex;
  gap: 10px;
}

.empty-result {
  margin-top: 40px;
  text-align: center;
}

.recent-searches {
  margin-top: 30px;
}

.recent-users {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-top: 10px;
}

.recent-user-tag {
  cursor: pointer;
  transition: all 0.3s;
}

.recent-user-tag:hover {
  transform: translateY(-2px);
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}
</style>
