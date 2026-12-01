<template>
  <div class="container">
    <div class="login-container">
      <div class="card">
        <h2 style="text-align: center;">Login</h2>
        <LoginForm />
        <p style="text-align: center; margin-top: 1rem; font-size: 0.9rem; color: #888;">
          Default user: admin / password
        </p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import LoginForm from '~/contexts/identity/presentation/LoginForm.vue'
</script>
