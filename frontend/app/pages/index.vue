<template>
  <div class="container">
    <div class="card">
      <div style="display: flex; justify-content: space-between; align-items: center;">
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
        <h3>Game Room</h3>
        <p>Multiplayer game lobby.</p>
        <button disabled>Coming Soon</button>
      </div>
      <div class="card">
        <h3>Settings</h3>
        <p>Manage your profile and preferences.</p>
        <button class="secondary">Open Settings</button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
definePageMeta({
  middleware: 'auth'
})

const { user, logout } = useAuth()


function handleChat() {
  
}

</script>
