<template>
  <div id="app">
    <el-container>
      <el-aside width="200px" class="fixed-aside">
        <el-menu
          :default-active="activeMenu"
          router
          background-color="#304156"
          text-color="#bfcbd9"
          active-text-color="#409EFF"
          :collapse="false"
          class="fixed-menu"
        >
          <div class="logo-section">
            <h2 class="logo">Fabric DeFi</h2>
            <p class="logo-sub">区块链金融</p>
          </div>

          <el-menu-item index="/">
            <i class="el-icon-s-data"></i>
            <span>仪表板</span>
          </el-menu-item>

          <el-menu-item index="/user-management">
            <i class="el-icon-user"></i>
            <span>用户管理</span>
          </el-menu-item>

          <el-menu-item index="/token-management">
            <i class="el-icon-coin"></i>
            <span>代币管理</span>
          </el-menu-item>

          <el-menu-item index="/liquidity-pool">
            <i class="el-icon-s-opportunity"></i>
            <span>流动性池</span>
          </el-menu-item>

          <el-menu-item index="/trading">
            <i class="el-icon-shopping-cart-full"></i>
            <span>交易市场</span>
          </el-menu-item>

          <el-menu-item index="/transactions">
            <i class="el-icon-document"></i>
            <span>交易历史</span>
          </el-menu-item>

          <el-menu-item index="/system">
            <i class="el-icon-setting"></i>
            <span>系统管理</span>
          </el-menu-item>
        </el-menu>
      </el-aside>

      <el-container class="main-container">
        <el-header class="fixed-header">
          <div class="header-content">
            <div class="system-status">
              <span class="status-item">
                <el-tag :type="systemStatus === 'online' ? 'success' : 'danger'" size="small">
                  {{ systemStatus === 'online' ? '在线' : '离线' }}
                </el-tag>
              </span>
              <span class="status-item">
                <i class="el-icon-connection"></i>
                Fabric SDK
              </span>
              <span class="status-item">
                <i class="el-icon-cpu"></i>
                {{ blockchainHeight }}
              </span>
            </div>
            <el-dropdown>
              <span class="user-info">
                <i class="el-icon-user"></i>
                管理员
              </span>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item>用户设置</el-dropdown-item>
                  <el-dropdown-item>系统设置</el-dropdown-item>
                  <el-dropdown-item divided @click="logout">退出登录</el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
          </div>
        </el-header>

        <el-main class="fixed-main">
          <router-view />
        </el-main>
      </el-container>
    </el-container>
  </div>
</template>

<script>
import { ref, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import fabricAPI from '@/api/fabric'

export default {
  name: 'App',
  setup() {
    const router = useRouter()
    const route = useRoute()
    const activeMenu = ref('/')
    const systemStatus = ref('online')
    const blockchainHeight = ref('--')

    const updateActiveMenu = () => {
      activeMenu.value = route.path
    }

    const checkSystemStatus = async () => {
      try {
        const response = await fabricAPI.testConnection()
        if (response.success) {
          systemStatus.value = 'online'
        } else {
          systemStatus.value = 'offline'
        }
      } catch {
        systemStatus.value = 'offline'
      }
    }

    const getBlockchainHeight = async () => {
      try {
        const response = await fabricAPI.getBlockchainInfo()
        if (response.success && response.data) {
          const match = response.data.match(/height: (\d+)/)
          if (match) {
            blockchainHeight.value = `区块: ${match[1]}`
          }
        }
      } catch {
        blockchainHeight.value = '--'
      }
    }

    const logout = () => {
      ElMessage.success('已退出登录')
      router.push('/')
    }

// initialise
    onMounted(() => {
      updateActiveMenu()
      checkSystemStatus()
      getBlockchainHeight()

      router.afterEach(() => {
        updateActiveMenu()
      })

      setInterval(() => {
        checkSystemStatus()
        getBlockchainHeight()
      }, 30000)
    })

    return {
      activeMenu,
      systemStatus,
      blockchainHeight,
      logout
    }
  }
}
</script>

<style>
#app {
  font-family: Avenir, Helvetica, Arial, sans-serif;
  -webkit-font-smoothing: antialiased;
  -moz-osx-font-smoothing: grayscale;
  color: #2c3e50;
  height: 100vh;
}

.fixed-aside {
  position: fixed;
  left: 0;
  top: 0;
  height: 100vh;
  z-index: 1000;
  overflow-y: auto;
}

.fixed-menu {
  height: 100vh;
  border-right: none;
}

.fixed-header {
  position: fixed;
  top: 0;
  left: 200px;
  right: 0;
  height: 60px;
  z-index: 999;
  background-color: #fff;
  padding: 0 20px;
  text-align: right;
  font-size: 12px;
  border-bottom: 1px solid #dcdfe6;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
}

.main-container {
  margin-left: 200px;
  margin-top: 60px;
  height: calc(100vh - 60px);
}

.fixed-main {
  padding: 20px;
  background-color: #f0f2f5;
  height: 100%;
  overflow-y: auto;
  overflow-x: hidden;
}

.logo-section {
  padding: 20px 15px;
  text-align: center;
  border-bottom: 1px solid #2c3e50;
}

.logo {
  color: #409EFF;
  margin: 0 0 5px;
  font-size: 20px;
}

.logo-sub {
  color: #bfcbd9;
  margin: 0;
  font-size: 12px;
}

.header-content {
  display: flex;
  justify-content: space-between;
  align-items: center;
  height: 100%;
}

.system-status {
  display: flex;
  gap: 15px;
  align-items: center;
}

.status-item {
  font-size: 12px;
  color: #606266;
  display: flex;
  align-items: center;
  gap: 5px;
}

.user-info {
  cursor: pointer;
  display: flex;
  align-items: center;
  gap: 5px;
}
</style>
