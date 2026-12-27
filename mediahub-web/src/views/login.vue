<script lang="ts" setup>
import { reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { loginPassword } from '../api/api'

const form = reactive({
  username: '',
  password: '',
})
const submitting = ref(false)

function submit() {
  if (submitting.value) {
    return
  }
  const username = form.username.trim()
  if (!username || !form.password) {
    ElMessage.error('请输入用户名和密码')
    return
  }
  submitting.value = true
  loginPassword<{ redirect_url: string }>({ username, password: form.password })
    .then((res) => {
      window.location.href = res.data?.redirect_url || '/'
    })
    .catch((err) => {
      if (err?.status === 401) {
        ElMessage.error('用户名或密码错误')
      } else if (err?.status === 400) {
        ElMessage.error('用户名需为 3-32 位字母、数字、点、下划线或连字符，密码至少 8 位')
      } else {
        ElMessage.error('登录失败，请稍后重试')
      }
    })
    .finally(() => {
      submitting.value = false
    })
}
</script>

<template>
  <div class="login-page">
    <el-card class="login-card">
      <template #header>
        <span>登录 MediaHub</span>
      </template>
      <el-form @submit.prevent="submit">
        <el-form-item label="用户名">
          <el-input v-model="form.username" autocomplete="username" maxlength="32" />
        </el-form-item>
        <el-form-item label="密码">
          <el-input v-model="form.password" type="password" show-password autocomplete="current-password" maxlength="72" />
        </el-form-item>
        <el-button type="primary" native-type="submit" :loading="submitting" style="width: 100%">登录</el-button>
      </el-form>
      <div class="login-hint">
        首次使用该用户名登录会自动创建账号。
        <a href="/">返回首页</a>
      </div>
    </el-card>
  </div>
</template>

<style scoped>
.login-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #f2f4f7;
}

.login-card {
  width: 24rem;
}

.login-hint {
  margin-top: 1rem;
  font-size: 0.85rem;
  color: #777;
  line-height: 1.6;
}
</style>
