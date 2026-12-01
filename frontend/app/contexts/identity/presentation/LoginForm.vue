<script setup lang="ts">
import { useAuth } from './useAuth'

const username = ref('')
const password = ref('')
const { login } = useAuth()

const handleLogin = () => login(username.value, password.value)
</script>

<template>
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
</template>
