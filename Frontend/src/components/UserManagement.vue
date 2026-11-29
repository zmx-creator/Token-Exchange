<template>
  <div class="user-management">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>用户管理</span>
          <div class="header-actions">
            <el-button type="primary" @click="showCreateDialog = true">
              <el-icon><Plus /></el-icon>
              创建用户
            </el-button>
            <el-button type="success" @click="refreshUserList">
              <el-icon><Refresh /></el-icon>
              刷新列表
            </el-button>
          </div>
        </div>
      </template>

      <div class="search-section">
        <el-input
          v-model="searchQuery"
          placeholder="输入用户ID搜索（支持精确和模糊搜索）"
          style="width: 300px; margin-right: 10px;"
          @keyup.enter="searchUser"
        >
          <template #prefix>
            <el-icon><Search /></el-icon>
          </template>
        </el-input>
        <el-button type="primary" @click="searchUser" :loading="searching">
          搜索
        </el-button>
        <el-button @click="resetSearch">
          重置
        </el-button>

        <div style="margin-top: 15px; display: flex; align-items: center; gap: 10px;">
          <el-input
            v-model="batchUserIds"
            placeholder="批量查询多个用户ID（用逗号分隔）"
            style="width: 400px;"
            @keyup.enter="batchSearchUsers"
          >
            <template #prefix>
              <el-icon><User /></el-icon>
            </template>
          </el-input>
          <el-button type="info" @click="batchSearchUsers" :loading="batchSearching">
            批量查询
          </el-button>
        </div>
      </div>

      <div class="user-list">
        <el-table
          :data="paginatedUsers"
          style="width: 100%"
          stripe
          v-loading="loading"
          @row-click="handleRowClick"
        >
          <el-table-column type="index" label="序号" width="60" />
          <el-table-column prop="userId" label="用户ID" width="150" />
          <el-table-column prop="username" label="用户名" width="120">
            <template #default="scope">
              {{ scope.row.username || '未设置' }}
            </template>
          </el-table-column>
          <el-table-column prop="authority" label="权限" width="100">
            <template #default="scope">
              <el-tag :type="scope.row.authority === 'admin' ? 'danger' : 'primary'">
                {{ scope.row.authority === 'admin' ? '管理员' : '普通用户' }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="balances" label="代币余额">
            <template #default="scope">
              <div class="balances">
                <el-tag size="small" type="success">BTC: {{ formatBalance(scope.row.balances?.['TokenA']) }}</el-tag>
                <el-tag size="small" type="warning">ETH: {{ formatBalance(scope.row.balances?.['TokenB']) }}</el-tag>
                <el-tag size="small" type="info">LP: {{ formatBalance(scope.row.balances?.['lp token']) }}</el-tag>
              </div>
            </template>
          </el-table-column>
          <el-table-column prop="createdAt" label="创建时间" width="180">
            <template #default="scope">
              {{ formatTime(scope.row.createdAt) }}
            </template>
          </el-table-column>
          <el-table-column label="操作" width="180" fixed="right">
            <template #default="scope">
              <div class="action-buttons">
                <el-button
                  type="text"
                  size="small"
                  @click.stop="viewUserDetail(scope.row)"
                >
                  详情
                </el-button>
                <el-button
                  type="text"
                  size="small"
                  @click.stop="editUser(scope.row)"
                >
                  编辑
                </el-button>
                <el-button
                  type="text"
                  size="small"
                  @click.stop="deleteUser(scope.row.userId)"
                  :disabled="scope.row.userId === 'Admin' || scope.row.authority === 'admin'"
                >
                  删除
                </el-button>
              </div>
            </template>
          </el-table-column>
        </el-table>

<!-- pagination -->
        <div class="pagination" v-if="filteredUsers.length > 0">
          <el-pagination
            v-model:current-page="currentPage"
            v-model:page-size="pageSize"
            :page-sizes="[10, 20, 50, 100]"
            layout="total, sizes, prev, pager, next, jumper"
            :total="filteredUsers.length"
            @size-change="handleSizeChange"
            @current-change="handleCurrentChange"
          />
        </div>

        <div v-if="filteredUsers.length === 0 && !loading" class="empty-state">
          <el-empty description="暂无用户数据，请搜索或创建用户" />
        </div>
      </div>

      <el-dialog v-model="showCreateDialog" title="创建新用户" width="500px" @closed="resetCreateForm">
        <el-form :model="newUser" label-width="100px" :rules="userRules" ref="createFormRef">
          <el-form-item label="用户ID" prop="userId" required>
            <el-input
              v-model="newUser.userId"
              placeholder="输入用户ID（3-20个字符）"
              :disabled="creatingUser"
            />
          </el-form-item>
          <el-form-item label="密码" prop="password" required>
            <el-input
              v-model="newUser.password"
              type="password"
              placeholder="输入密码（至少6个字符）"
              show-password
              :disabled="creatingUser"
            />
          </el-form-item>
          <el-form-item label="确认密码" prop="confirmPassword" required>
            <el-input
              v-model="newUser.confirmPassword"
              type="password"
              placeholder="确认密码"
              show-password
              :disabled="creatingUser"
            />
          </el-form-item>
          <el-form-item label="权限" prop="authority" required>
            <el-select v-model="newUser.authority" placeholder="选择权限" :disabled="creatingUser">
              <el-option label="普通用户" value="user" />
              <el-option label="管理员" value="admin" />
            </el-select>
          </el-form-item>
          <el-form-item label="初始余额">
            <div class="initial-balances">
              <el-input-number
                v-model="newUser.TokenACount"
                placeholder="BTC"
                :min="0"
                :step="100"
                controls-position="right"
                style="width: 120px; margin-right: 10px;"
                :disabled="creatingUser"
              >
                <template #prepend>BTC</template>
              </el-input-number>
              <el-input-number
                v-model="newUser.TokenBCount"
                placeholder="ETH"
                :min="0"
                :step="100"
                controls-position="right"
                style="width: 120px;"
                :disabled="creatingUser"
              >
                <template #prepend>ETH</template>
              </el-input-number>
            </div>
          </el-form-item>
        </el-form>
        <template #footer>
          <span class="dialog-footer">
            <el-button @click="showCreateDialog = false" :disabled="creatingUser">取消</el-button>
            <el-button type="primary" @click="createUser" :loading="creatingUser">
              确认创建
            </el-button>
          </span>
        </template>
      </el-dialog>

      <el-dialog v-model="detailDialogVisible" :title="`用户详情 - ${selectedUser?.userId}`" width="700px">
        <div v-if="selectedUser" class="user-detail">
          <el-tabs v-model="activeTab">
            <el-tab-pane label="基本信息" name="basic">
              <el-descriptions :column="2" border>
                <el-descriptions-item label="用户ID">{{ selectedUser.userId }}</el-descriptions-item>
                <el-descriptions-item label="用户名">{{ selectedUser.username || '未设置' }}</el-descriptions-item>
                <el-descriptions-item label="权限">
                  <el-tag :type="selectedUser.authority === 'admin' ? 'danger' : 'primary'">
                    {{ selectedUser.authority === 'admin' ? '管理员' : '普通用户' }}
                  </el-tag>
                </el-descriptions-item>
                <el-descriptions-item label="创建时间">{{ formatTime(selectedUser.createdAt) }}</el-descriptions-item>
                <el-descriptions-item label="状态">
                  <el-tag :type="selectedUser.status === 'active' ? 'success' : 'danger'">
                    {{ selectedUser.status === 'active' ? '活跃' : '禁用' }}
                  </el-tag>
                </el-descriptions-item>
              </el-descriptions>
            </el-tab-pane>

            <el-tab-pane label="代币余额" name="balances">
              <div class="balances-detail">
                <el-row :gutter="20">
                  <el-col :span="8">
                    <el-card shadow="never" class="balance-card">
                      <div class="balance-header">
                        <h4>BTC</h4>
                        <el-tag type="success">BTC</el-tag>
                      </div>
                      <div class="balance-amount">
                        {{ formatBalance(selectedUser.balances?.['TokenA']) }}
                      </div>
                    </el-card>
                  </el-col>
                  <el-col :span="8">
                    <el-card shadow="never" class="balance-card">
                      <div class="balance-header">
                        <h4>ETH</h4>
                        <el-tag type="warning">ETH</el-tag>
                      </div>
                      <div class="balance-amount">
                        {{ formatBalance(selectedUser.balances?.['TokenB']) }}
                      </div>
                    </el-card>
                  </el-col>
                  <el-col :span="8">
                    <el-card shadow="never" class="balance-card">
                      <div class="balance-header">
                        <h4>LP (流动性代币)</h4>
                        <el-tag type="info">LP Token</el-tag>
                      </div>
                      <div class="balance-amount">
                        {{ formatBalance(selectedUser.balances?.['lp token']) }}
                      </div>
                    </el-card>
                  </el-col>
                </el-row>

                <div class="balance-actions" style="margin-top: 20px;">
                  <el-button type="primary" @click="refreshUserBalances(selectedUser.userId)">
                    刷新余额
                  </el-button>
                  <el-button type="success" @click="showTransferDialog = true">
                    转账
                  </el-button>
                  <el-button type="warning" @click="showAllowanceDialog = true">
                    授权
                  </el-button>
                </div>
              </div>
            </el-tab-pane>

            <el-tab-pane label="交易历史" name="transactions">
              <div class="transactions-tabs">
                <el-radio-group v-model="transactionType" size="small" style="margin-bottom: 15px;">
                  <el-radio-button label="transfer">转账记录</el-radio-button>
                  <el-radio-button label="swap">兑换记录</el-radio-button>
                  <el-radio-button label="lp">流动性记录</el-radio-button>
                </el-radio-group>

                <el-table :data="userTransactions" style="width: 100%" size="small" v-loading="loadingTransactions">
                  <el-table-column prop="txId" label="交易ID" width="200" show-overflow-tooltip />
                  <el-table-column prop="type" label="类型" width="100">
                    <template #default="scope">
                      <el-tag :type="getTransactionTagType(scope.row.type)" size="small">
                        {{ getTransactionTypeText(scope.row.type) }}
                      </el-tag>
                    </template>
                  </el-table-column>
                  <el-table-column prop="amount" label="金额" width="100" />
                  <el-table-column prop="tokenType" label="代币" width="100" />
                  <el-table-column prop="timestamp" label="时间" width="180">
                    <template #default="scope">
                      {{ formatTime(scope.row.timestamp) }}
                    </template>
                  </el-table-column>
                </el-table>

                <div v-if="userTransactions.length === 0 && !loadingTransactions" class="empty-transactions">
                  暂无交易记录
                </div>
              </div>
            </el-tab-pane>
          </el-tabs>
        </div>
      </el-dialog>

      <el-dialog v-model="showTransferDialog" title="转账" width="500px" @open="onTransferDialogOpen" @closed="resetTransferForm">
        <el-form :model="transferForm" label-width="100px" :rules="transferRules" ref="transferFormRef">
          <el-form-item label="转出账户" prop="from" required>
            <el-input v-model="transferForm.from" placeholder="输入转出账户" disabled />
          </el-form-item>
          <el-form-item label="转入账户" prop="to" required>
            <el-input v-model="transferForm.to" placeholder="输入转入账户" />
          </el-form-item>
          <el-form-item label="代币类型" prop="tokenType" required>
            <el-select v-model="transferForm.tokenType" placeholder="选择代币类型">
              <el-option label="BTC" value="TokenA" />
              <el-option label="ETH" value="TokenB" />
            </el-select>
          </el-form-item>
          <el-form-item label="转账金额" prop="amount" required>
            <el-input-number
              v-model="transferForm.amount"
              placeholder="输入金额"
              :min="0"
              :step="10"
              controls-position="right"
              style="width: 100%;"
            />
          </el-form-item>
        </el-form>
        <template #footer>
          <span class="dialog-footer">
            <el-button @click="showTransferDialog = false">取消</el-button>
            <el-button type="primary" @click="doTransfer" :loading="transferring">
              确认转账
            </el-button>
          </span>
        </template>
      </el-dialog>

      <el-dialog v-model="showAllowanceDialog" title="授权" width="500px" @open="onAllowanceDialogOpen" @closed="resetAllowanceForm">
        <el-form :model="allowanceForm" label-width="100px" :rules="allowanceRules" ref="allowanceFormRef">
          <el-form-item label="授权人" prop="owner" required>
            <el-input v-model="allowanceForm.owner" placeholder="输入授权人账户" disabled />
          </el-form-item>
          <el-form-item label="被授权人" prop="spender" required>
            <el-input v-model="allowanceForm.spender" placeholder="输入被授权人账户" />
          </el-form-item>
          <el-form-item label="代币类型" prop="tokenType" required>
            <el-select v-model="allowanceForm.tokenType" placeholder="选择代币类型">
              <el-option label="BTC" value="TokenA" />
              <el-option label="ETH" value="TokenB" />
            </el-select>
          </el-form-item>
          <el-form-item label="授权金额" prop="amount" required>
            <el-input-number
              v-model="allowanceForm.amount"
              placeholder="输入授权金额"
              :min="0"
              :step="10"
              controls-position="right"
              style="width: 100%;"
            />
          </el-form-item>
        </el-form>
        <template #footer>
          <span class="dialog-footer">
            <el-button @click="showAllowanceDialog = false">取消</el-button>
            <el-button type="primary" @click="doAllowance" :loading="givingAllowance">
              确认授权
            </el-button>
          </span>
        </template>
      </el-dialog>

      <el-dialog v-model="showEditDialog" title="编辑用户" width="500px" @closed="resetEditForm">
        <el-form :model="editUserForm" label-width="100px" ref="editFormRef">
          <el-form-item label="用户ID">
            <el-input v-model="editUserForm.userId" disabled />
          </el-form-item>
          <el-form-item label="权限">
            <el-select v-model="editUserForm.authority" placeholder="选择权限">
              <el-option label="普通用户" value="user" />
              <el-option label="管理员" value="admin" />
            </el-select>
          </el-form-item>
          <el-form-item label="更新代币余额">
            <div class="update-balances">
              <el-input-number
                v-model="editUserForm.TokenACount"
                placeholder="BTC"
                :min="0"
                :step="100"
                controls-position="right"
                style="width: 120px; margin-right: 10px;"
              >
                <template #prepend>BTC</template>
              </el-input-number>
              <el-input-number
                v-model="editUserForm.TokenBCount"
                placeholder="ETH"
                :min="0"
                :step="100"
                controls-position="right"
                style="width: 120px;"
              >
                <template #prepend>ETH</template>
              </el-input-number>
            </div>
          </el-form-item>
        </el-form>
        <template #footer>
          <span class="dialog-footer">
            <el-button @click="showEditDialog = false">取消</el-button>
            <el-button type="primary" @click="updateUser" :loading="updatingUser">
              保存更改
            </el-button>
          </span>
        </template>
      </el-dialog>
    </el-card>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Search, Plus, Refresh, User } from '@element-plus/icons-vue'
import fabricAPI from '@/api/fabric'

const users = ref([])
const filteredUsers = ref([])
const loading = ref(false)
const searching = ref(false)
const batchSearching = ref(false)
const creatingUser = ref(false)
const transferring = ref(false)
const givingAllowance = ref(false)
const updatingUser = ref(false)
const loadingTransactions = ref(false)

// pagination
const currentPage = ref(1)
const pageSize = ref(10)

const searchQuery = ref('')
const batchUserIds = ref('')

const showCreateDialog = ref(false)
const detailDialogVisible = ref(false)
const showTransferDialog = ref(false)
const showAllowanceDialog = ref(false)
const showEditDialog = ref(false)
const activeTab = ref('basic')
const transactionType = ref('transfer')

const newUser = reactive({
  userId: '',
  password: '',
  confirmPassword: '',
  authority: 'user',
  TokenACount: 1000,
  TokenBCount: 1000,
  lpTokenCount: 0
})

const selectedUser = ref(null)
const userTransactions = ref([])

const transferForm = reactive({
  from: '',
  to: '',
  amount: 0,
  tokenType: 'TokenA'
})

const allowanceForm = reactive({
  owner: '',
  spender: '',
  amount: 0,
  tokenType: 'TokenA'
})

const editUserForm = reactive({
  userId: '',
  authority: '',
  TokenACount: 0,
  TokenBCount: 0,
  lpTokenCount: 0
})

// form references
const createFormRef = ref()
const transferFormRef = ref()
const allowanceFormRef = ref()
const editFormRef = ref()

// validation rules
const userRules = {
  userId: [
    { required: true, message: '请输入用户ID', trigger: 'blur' },
    { min: 3, max: 20, message: '用户ID长度在3-20个字符', trigger: 'blur' }
  ],
  password: [
    { required: true, message: '请输入密码', trigger: 'blur' },
    { min: 6, message: '密码长度至少6个字符', trigger: 'blur' }
  ],
  confirmPassword: [
    { required: true, message: '请确认密码', trigger: 'blur' },
    {
      validator: (rule, value, callback) => {
        if (value !== newUser.password) {
          callback(new Error('两次输入的密码不一致'))
        } else {
          callback()
        }
      },
      trigger: 'blur'
    }
  ],
  authority: [
    { required: true, message: '请选择权限', trigger: 'change' }
  ]
}

const transferRules = {
  to: [
    { required: true, message: '请输入转入账户', trigger: 'blur' }
  ],
  tokenType: [
    { required: true, message: '请选择代币类型', trigger: 'change' }
  ],
  amount: [
    { required: true, message: '请输入转账金额', trigger: 'blur' },
    { type: 'number', min: 0.01, message: '金额必须大于0', trigger: 'blur' }
  ]
}

const allowanceRules = {
  spender: [
    { required: true, message: '请输入被授权人账户', trigger: 'blur' }
  ],
  tokenType: [
    { required: true, message: '请选择代币类型', trigger: 'change' }
  ],
  amount: [
    { required: true, message: '请输入授权金额', trigger: 'blur' },
    { type: 'number', min: 0.01, message: '金额必须大于0', trigger: 'blur' }
  ]
}

// computed properties
const paginatedUsers = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  const end = start + pageSize.value
  return filteredUsers.value.slice(start, end)
})

watch(transactionType, (newType) => {
  if (selectedUser.value) {
    loadUserTransactions(selectedUser.value.userId, newType)
  }
})

// lifecycle
onMounted(() => {
  loadAllUsers()
})

// methods
const loadAllUsers = async () => {
  loading.value = true
  try {
    const response = await fabricAPI.getAllUsers()
    if (response.success && response.data) {
      let userList
      try {
        userList = typeof response.data === 'string'
          ? JSON.parse(response.data)
          : response.data
      } catch (e) {
        console.error('解析用户列表失败:', e)
        userList = []
      }

      if (Array.isArray(userList) && userList.length > 0) {
        const userPromises = userList.map(async (user) => {
          try {
            const userData = await fetchUserData(user.userID || user.userId)
            return userData
          } catch (error) {
            console.error(`获取用户 ${user.userID || user.userId} 详细信息失败:`, error)
            return {
              userId: user.userID || user.userId,
              username: user.userID || user.userId,
              authority: user.authority || 'user',
              balances: user.balances || {},
              createdAt: Date.now(),
              status: 'active'
            }
          }
        })

        const allUsersData = await Promise.all(userPromises)
        users.value = allUsersData.filter(user => user !== null)
        filteredUsers.value = [...users.value]
        currentPage.value = 1

        ElMessage.success(`成功加载 ${users.value.length} 个用户`)
      } else {
        users.value = []
        filteredUsers.value = []
        ElMessage.info('当前没有用户数据')
      }
    } else {
      users.value = []
      filteredUsers.value = []
      if (response.message) {
        ElMessage.warning(response.message)
      }
    }
  } catch (error) {
    console.error('加载所有用户失败:', error)
    ElMessage.error('加载用户列表失败: ' + error.message)
    users.value = []
    filteredUsers.value = []
  } finally {
    loading.value = false
  }
}

const loadDefaultUsers = async () => {
  try {
    const adminUser = await fetchUserData('Admin')
    if (adminUser) {
      users.value = [adminUser]
      filteredUsers.value = [adminUser]
    }
  } catch (error) {
    console.log('默认用户加载失败，可能尚未创建')
  }
}

const fetchUserData = async (userId) => {
  try {
    const [accountResponse, balancesResponse] = await Promise.all([
      fabricAPI.getUserAccount(userId),
      fabricAPI.getAllUserBalances(userId)
    ])

    if (accountResponse.success && balancesResponse.success) {
      let accountData
      let balances

      try {
        accountData = typeof accountResponse.data === 'string'
          ? JSON.parse(accountResponse.data)
          : accountResponse.data

        balances = typeof balancesResponse.data === 'string'
          ? JSON.parse(balancesResponse.data)
          : balancesResponse.data

        if (balances && balances.balances) {
          balances = balances.balances
        }

      } catch (e) {
        console.error('解析数据失败:', e)
        accountData = accountResponse.data
        balances = balancesResponse.data

        if (balances && balances.data) {
          balances = balances.data
          if (balances.balances) {
            balances = balances.balances
          }
        }
      }

      console.log('accountData:', accountData)
      console.log('balances:', balances)

      return {
        userId: accountData.userID || accountData.UserID || userId,
        username: accountData.userID || accountData.UserID || userId,
        authority: accountData.authority || accountData.Authority || 'user',
        balances: balances || accountData.balances || {},
        createdAt: accountData.createTime || accountData.CreatedAt || Date.now(),
        status: 'active'
      }
    } else {
      console.error('获取用户数据失败:', accountResponse, balancesResponse)
      if (accountResponse.success) {
        let accountData = accountResponse.data
        try {
          if (typeof accountData === 'string') {
            accountData = JSON.parse(accountData)
          }
        } catch (e) {
        }

        return {
          userId: accountData?.userID || accountData?.UserID || userId,
          username: accountData?.userID || accountData?.UserID || userId,
          authority: accountData?.authority || accountData?.Authority || 'user',
          balances: accountData?.balances || {},
          createdAt: accountData?.createTime || accountData?.CreatedAt || Date.now(),
          status: 'active'
        }
      }
      return null
    }
  } catch (error) {
    console.error('获取用户数据失败:', error)
    return null
  }
}

const refreshUserList = () => {
  loadAllUsers()
}

const searchUser = async () => {
  if (!searchQuery.value.trim()) {
    ElMessage.warning('请输入搜索内容')
    return
  }

  searching.value = true
  try {
    const userId = searchQuery.value.trim()
    const userData = await fetchUserData(userId)

    if (userData) {
      const existingIndex = users.value.findIndex(u => u.userId === userData.userId)
      if (existingIndex !== -1) {
        users.value[existingIndex] = userData
      } else {
        users.value.push(userData)
      }

      filteredUsers.value = users.value.filter(user =>
        user.userId.toLowerCase().includes(userId.toLowerCase())
      )

      currentPage.value = 1
      ElMessage.success(`找到用户: ${userData.userId}`)
    } else {
      filteredUsers.value = users.value.filter(user =>
        user.userId.toLowerCase().includes(userId.toLowerCase())
      )

      if (filteredUsers.value.length === 0) {
        ElMessage.warning('未找到匹配的用户')
      }
    }
  } catch (error) {
    ElMessage.error('搜索失败: ' + error.message)
  } finally {
    searching.value = false
  }
}

const batchSearchUsers = async () => {
  if (!batchUserIds.value.trim()) {
    ElMessage.warning('请输入用户ID列表')
    return
  }

  batchSearching.value = true
  try {
    const userIds = batchUserIds.value
      .split(',')
      .map(id => id.trim())
      .filter(id => id.length > 0)

    if (userIds.length === 0) {
      ElMessage.warning('请输入有效的用户ID')
      return
    }

    const searchPromises = userIds.map(userId => fetchUserData(userId))
    const results = await Promise.all(searchPromises)

    const validUsers = results.filter(user => user !== null)

    if (validUsers.length > 0) {
      validUsers.forEach(user => {
        const existingIndex = users.value.findIndex(u => u.userId === user.userId)
        if (existingIndex !== -1) {
          users.value[existingIndex] = user
        } else {
          users.value.push(user)
        }
      })

      filteredUsers.value = [...users.value]
      currentPage.value = 1
      ElMessage.success(`成功加载 ${validUsers.length} 个用户`)
    } else {
      ElMessage.warning('未找到任何有效的用户')
    }
  } catch (error) {
    ElMessage.error('批量查询失败: ' + error.message)
  } finally {
    batchSearching.value = false
  }
}

const resetSearch = () => {
  searchQuery.value = ''
  batchUserIds.value = ''
  filteredUsers.value = [...users.value]
  currentPage.value = 1
}

const createUser = async () => {
  if (!createFormRef.value) return

  try {
    await createFormRef.value.validate()
  } catch (error) {
    return
  }

  creatingUser.value = true
  try {
    const response = await fabricAPI.createUserAccount({
      userId: newUser.userId,
      password: newUser.password,
      authority: newUser.authority
    })

    if (response.success) {
      ElMessage.success('用户创建成功！')
      showCreateDialog.value = false

     await updateUserAccount(newUser.userId, {
          TokenACount: newUser.TokenACount.toString(),
          TokenBCount: newUser.TokenBCount.toString(),
          lpTokenCount: newUser.lpTokenCount.toString()
        })

      refreshUserList()
    } else {
      ElMessage.error('创建失败：' + response.message)
    }
  } catch (error) {
    ElMessage.error('创建用户失败：' + error.message)
    console.error('创建用户详细错误:', error)
  } finally {
    creatingUser.value = false
  }
}

const updateUserAccount = async (userId, data) => {
  try {
    const response = await fabricAPI.updateUserAccount({
      userId,
      TokenAType: 'TokenA',
      TokenACount: data.TokenACount,
      TokenBType: 'TokenB',
      TokenBCount: data.TokenBCount,
      lpTokenType: 'lp token',
      lpTokenCount: '0'
    })

    if (response.success) {
      ElMessage.success('用户余额更新成功')
      return true
    } else {
      ElMessage.error('更新失败：' + response.message)
      return false
    }
  } catch (error) {
    console.error('更新用户账户失败:', error)
    ElMessage.error('更新用户账户失败：' + error.message)
    return false
  }
}

const viewUserDetail = async (user) => {
  selectedUser.value = user
  detailDialogVisible.value = true

  try {
    const userData = await fetchUserData(user.userId)
    if (userData) {
      selectedUser.value = userData
    } else {
      ElMessage.warning('未能获取用户详细信息')
    }

    loadUserTransactions(user.userId, transactionType.value)
  } catch (error) {
    console.error('加载用户详情失败:', error)
    ElMessage.error('加载用户详情失败：' + error.message)
  }
}

const editUser = (user) => {
  selectedUser.value = user
  Object.assign(editUserForm, {
    userId: user.userId,
    authority: user.authority,
    TokenACount: parseFloat(user.balances?.['TokenA'] || 0),
    TokenBCount: parseFloat(user.balances?.['TokenB'] || 0),
    lpTokenCount: parseFloat(0)
  })
  showEditDialog.value = true
}

const updateUser = async () => {
  updatingUser.value = true
  try {
    const success = await updateUserAccount(editUserForm.userId, {
      TokenACount: editUserForm.TokenACount.toString(),
      TokenBCount: editUserForm.TokenBCount.toString(),
      lpTokenCount: '0'
    })

    if (success) {
      const updatedUser = await fetchUserData(editUserForm.userId)
      if (updatedUser) {
        const index = users.value.findIndex(u => u.userId === updatedUser.userId)
        if (index !== -1) {
          users.value[index] = updatedUser
        }
        if (selectedUser.value && selectedUser.value.userId === updatedUser.userId) {
          selectedUser.value = updatedUser
        }
        filteredUsers.value = [...users.value]
      }

      ElMessage.success('用户信息更新成功！')
      showEditDialog.value = false
    }
  } catch (error) {
    ElMessage.error('更新用户失败：' + error.message)
  } finally {
    updatingUser.value = false
  }
}

const deleteUser = async (userId) => {
  if (userId === 'Admin' || users.value.find(u => u.userId === userId)?.authority === 'admin') {
    ElMessage.warning('不能删除管理员账户')
    return
  }

  try {
    await ElMessageBox.confirm(
      `确定要删除用户 ${userId} 吗？此操作不可撤销。`,
      '删除确认',
      {
        confirmButtonText: '确定删除',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    const response = await fabricAPI.deleteUserAccount(userId)
    if (response.success) {
      users.value = users.value.filter(u => u.userId !== userId)
      filteredUsers.value = filteredUsers.value.filter(u => u.userId !== userId)

      ElMessage.success('用户删除成功！')
    } else {
      ElMessage.error('删除失败：' + response.message)
    }
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('删除用户失败：' + error.message)
    }
  }
}

const doTransfer = async () => {
  if (!transferFormRef.value) return

  try {
    await transferFormRef.value.validate()
  } catch (error) {
    return
  }

  transferring.value = true
  try {
    const response = await fabricAPI.transfer({
      from: transferForm.from,
      to: transferForm.to,
      amount: transferForm.amount.toString(),
      tokenType: transferForm.tokenType
    })

    if (response.success) {
      ElMessage.success('转账成功！')
      showTransferDialog.value = false

      await refreshUserBalances(transferForm.from)
      await refreshUserBalances(transferForm.to)
    } else {
      ElMessage.error('转账失败：' + response.message)
    }
  } catch (error) {
    ElMessage.error('转账失败：' + error.message)
  } finally {
    transferring.value = false
  }
}

const doAllowance = async () => {
  if (!allowanceFormRef.value) return

  try {
    await allowanceFormRef.value.validate()
  } catch (error) {
    return
  }

  givingAllowance.value = true
  try {
    const response = await fabricAPI.giveAllowance({
      owner: allowanceForm.owner,
      spender: allowanceForm.spender,
      amount: allowanceForm.amount.toString(),
      tokenType: allowanceForm.tokenType
    })

    if (response.success) {
      ElMessage.success('授权成功！')
      showAllowanceDialog.value = false
    } else {
      ElMessage.error('授权失败：' + response.message)
    }
  } catch (error) {
    ElMessage.error('授权失败：' + error.message)
  } finally {
    givingAllowance.value = false
  }
}

const refreshUserBalances = async (userId) => {
  try {
    const response = await fabricAPI.getAllUserBalances(userId)
    if (response.success) {
      let balances
      try {
        balances = typeof response.data === 'string' ? JSON.parse(response.data) : response.data
      } catch (e) {
        balances = response.data
      }

      if (selectedUser.value && selectedUser.value.userId === userId) {
        selectedUser.value.balances = balances
      }
      const userIndex = users.value.findIndex(u => u.userId === userId)
      if (userIndex !== -1) {
        users.value[userIndex].balances = balances
        filteredUsers.value = [...users.value]
      }
      ElMessage.success('余额刷新成功！')
    } else {
      ElMessage.error('刷新余额失败：' + response.message)
    }
  } catch (error) {
    ElMessage.error('刷新余额失败：' + error.message)
  }
}

const loadUserTransactions = async (userId, type) => {
  loadingTransactions.value = true
  try {
    const response = await fabricAPI.searchTransactions(userId, type)
    if (response.success && response.data) {
      let txData
      try {
        txData = typeof response.data === 'string' ? JSON.parse(response.data) : response.data
      } catch (e) {
        txData = response.data
      }

      if (Array.isArray(txData)) {
        userTransactions.value = txData
          .map(tx => ({
            ...tx,
            txId: tx.TransactionID || tx.TxID || tx.RecordID || tx.txId || '--',
            amount: tx.Amount || tx.AmountIn || tx.AmountOut,
            tokenType: tx.TokenType || tx.tokenType,
            timestamp: tx.Time || tx.timestamp || tx.txTime || Date.now(),
            status: 'success'
          }))
          .sort((a, b) => (b.timestamp || 0) - (a.timestamp || 0))
      } else {
        userTransactions.value = []
      }
    } else {
      userTransactions.value = []
    }
  } catch (error) {
    console.error('加载用户交易历史失败:', error)
    userTransactions.value = []
  } finally {
    loadingTransactions.value = false
  }
}

const handleRowClick = (user) => {
  viewUserDetail(user)
}

const handleSizeChange = (size) => {
  pageSize.value = size
  currentPage.value = 1
}

const handleCurrentChange = (page) => {
  currentPage.value = page
}

const formatTime = (timestamp) => {
  if (!timestamp) return '--'
  const date = new Date(Number(timestamp))
  return date.toLocaleString('zh-CN')
}

const formatBalance = (balance) => {
  if (!balance || balance === '0' || balance === '0.0') return '0.0000'

  try {
    const num = parseFloat(balance)
    if (isNaN(num)) return '0.0000'

    return num.toLocaleString('zh-CN', {
      minimumFractionDigits: 4,
      maximumFractionDigits: 4
    })
  } catch {
    return '0.0000'
  }
}

const getTransactionTagType = (type) => {
  const typeMap = {
    'transfer': 'info',
    'transferFrom': 'info',
    'buy': 'success',
    'sell': 'danger',
    'stake': 'warning',
    'unstake': 'primary',
    'lp': 'warning'
  }
  return typeMap[type?.toLowerCase()] || 'info'
}

const getTransactionTypeText = (type) => {
  const typeMap = {
    'transfer': '转账',
    'transferFrom': '授权转账',
    'buy': '买入',
    'sell': '卖出',
    'stake': '质押',
    'unstake': '解押',
    'lp': '流动性'
  }
  return typeMap[type?.toLowerCase()] || type || '未知'
}

const onTransferDialogOpen = () => {
  if (selectedUser.value) {
    transferForm.from = selectedUser.value.userId
  }
}

const onAllowanceDialogOpen = () => {
  if (selectedUser.value) {
    allowanceForm.owner = selectedUser.value.userId
  }
}

// reset the form
const resetCreateForm = () => {
  Object.assign(newUser, {
    userId: '',
    password: '',
    confirmPassword: '',
    authority: 'user',
    TokenACount: 1000,
    TokenBCount: 1000,
    lpTokenCount: 0
  })
}

const resetTransferForm = () => {
  Object.assign(transferForm, {
    from: '',
    to: '',
    amount: 0,
    tokenType: 'TokenA'
  })
}

const resetAllowanceForm = () => {
  Object.assign(allowanceForm, {
    owner: '',
    spender: '',
    amount: 0,
    tokenType: 'TokenA'
  })
}

const resetEditForm = () => {
  Object.assign(editUserForm, {
    userId: '',
    authority: '',
    TokenACount: 0,
    TokenBCount: 0,
    lpTokenCount: 0
  })
}
</script>

<style scoped>
.user-management {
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
  gap: 10px;
}

.search-section {
  margin-bottom: 20px;
  display: flex;
  flex-direction: column;
  gap: 15px;
}

.user-list {
  min-height: 400px;
}

.balances {
  display: flex;
  flex-wrap: wrap;
  gap: 5px;
}

.action-buttons {
  display: flex;
  gap: 8px;
}

.pagination {
  margin-top: 20px;
  display: flex;
  justify-content: center;
}

.empty-state {
  padding: 40px 0;
  text-align: center;
  color: #999;
}

.initial-balances,
.update-balances {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
}

.user-detail {
  max-height: 60vh;
  overflow-y: auto;
}

.balances-detail {
  padding: 10px;
}

.balance-card {
  text-align: center;
}

.balance-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 10px;
}

.balance-header h4 {
  margin: 0;
  font-size: 14px;
}

.balance-amount {
  font-size: 24px;
  font-weight: bold;
  color: #409EFF;
}

.balance-actions {
  display: flex;
  gap: 10px;
  justify-content: center;
}

.transactions-tabs {
  min-height: 300px;
}

.empty-transactions {
  padding: 40px 0;
  text-align: center;
  color: #999;
  font-size: 14px;
}
</style>
