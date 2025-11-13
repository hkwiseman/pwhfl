<template>
  <div class="dashboard-container">
    <header class="dashboard-header">
      <h1>Dashboard</h1>
      <div class="user-info">
        <span>Welcome, {{ authStore.user?.username }}!</span>
        <div class="header-actions">
          <button @click="handleLogout" class="logout-button">Logout</button>
        </div>
      </div>
    </header>
    <main class="dashboard-content">
      <div class="welcome-card">
        <h2>Welcome to PWHFL</h2>
        <p>Your hockey fantasy sports dashboard is ready. More features coming soon!</p>
        <div class="user-details">
          <p><strong>Username:</strong> {{ authStore.user?.username }}</p>
          <p><strong>Email:</strong> {{ authStore.user?.email }}</p>
          <p><strong>Member since:</strong> {{ formatDate(authStore.user?.created_at) }}</p>
        </div>
      </div>
    </main>
  </div>
</template>

<script setup>
import { useRouter } from 'vue-router'
import { useAuthStore } from '../store/auth'

const router = useRouter()
const authStore = useAuthStore()

const handleLogout = async () => {
  await authStore.logout()
  router.push('/login')
}

const formatDate = (dateString) => {
  if (!dateString) return 'N/A'
  const date = new Date(dateString)
  return date.toLocaleDateString()
}
</script>

<style scoped>
.dashboard-container {
  min-height: 100vh;
  background: #f5f5f5;
}

.dashboard-header {
  background: white;
  padding: 20px 40px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.dashboard-header h1 {
  margin: 0;
  color: #333;
}

.user-info {
  display: flex;
  align-items: center;
  gap: 20px;
}

.header-actions {
  display: flex;
  align-items: center;
  gap: 15px;
}

.logout-button {
  padding: 8px 16px;
  background: #e74c3c;
  color: white;
  border: none;
  border-radius: 5px;
  cursor: pointer;
  font-weight: 500;
  transition: background 0.3s;
}

.logout-button:hover {
  background: #c0392b;
}

.dashboard-content {
  padding: 40px;
  max-width: 1200px;
  margin: 0 auto;
}

.welcome-card {
  background: white;
  border-radius: 10px;
  padding: 40px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
}

.welcome-card h2 {
  margin-top: 0;
  color: #333;
}

.welcome-card p {
  color: #666;
  line-height: 1.6;
}

.user-details {
  margin-top: 30px;
  padding-top: 30px;
  border-top: 1px solid #eee;
}

.user-details p {
  margin: 10px 0;
  color: #555;
}
</style>

