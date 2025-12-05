<template>
  <div class="container">
    <div class="login-container">
      <div class="card">
        <h2 style="text-align: center;">Login</h2>
        <form @submit.prevent="handleLogin">
          <div>
            <label for="username">Username</label>
            <input type="text" id="username" v-model="username" placeholder="Enter username" required />
          </div>
          <div>
            <label for="password">Password</label>
            <input type="password" id="password" v-model="password" placeholder="Enter password" required />
          </div>
          <button type="submit">Sign In</button>
        </form>
        <p style="text-align: center; margin-top: 1rem; font-size: 0.9rem; color: #888;">
          Default user: admin / password
        </p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
const username = ref('')
const password = ref('')
const { login } = useAuth()

const handleLogin = async () => {
  await login(username.value, password.value)
}
</script>
