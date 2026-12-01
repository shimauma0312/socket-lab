<template>
  <div class="container">
    <div class="card">
      <div style="gap: 18px; display: flex; justify-content: space-between; align-items: center;">
        <h1>Welcome, {{ user?.username }}!</h1>
        <button class="secondary" @click="logout" style="width: auto;">Logout</button>
      </div>
      <p>Select an activity to start:</p>
    </div>

    <div class="dashboard-grid">
      <div class="card">
        <h3>Socket Chat</h3>
        <p>Real-time chat room using WebSockets.</p>
        <NuxtLink to="/chat">
          <button>Enter Chat</button>
        </NuxtLink>
      </div>
      <div class="card">
        <h3>Live Logs</h3>
        <p>Real-time application logs.</p>
        <NuxtLink to="/logs">
          <button>Open Logs</button>
        </NuxtLink>
      </div>
      <!-- <div class="card">
        <h3></h3>
        <p></p>
        <button disabled></button>
      </div> -->
    </div>
  </div>
</template>

<script setup lang="ts">
import { useAuth } from '~/contexts/identity/presentation/useAuth'

definePageMeta({
  middleware: 'auth'
})

const { user, logout } = useAuth()
</script>
