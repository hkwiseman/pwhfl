<template>
  <div class="demo-container">
    <div class="demo-header">
      <h1 class="demo-title">Scoped CSS Demo</h1>
      <p class="demo-subtitle">Examples using scoped CSS styling approach</p>
      <router-link to="/" class="back-link">← Back to Home</router-link>
    </div>
    
    <div class="demo-grid">
      <div class="demo-section">
        <div class="section-header">
          <h2>Player Cards with Scoped CSS</h2>
          <p class="section-description">
            Styles are defined in a scoped &lt;style&gt; block. Clean HTML with semantic class names.
            Each component has isolated styles that don't affect other components.
          </p>
        </div>
        <div class="card-container">
          <PlayerCardScoped 
            v-for="player in players" 
            :key="player.id"
            :player="player" 
          />
        </div>
      </div>
      
      <div class="demo-section">
        <div class="section-header">
          <h2>Alternative Styling Example</h2>
          <p class="section-description">
            Same component structure, different styling approach. Both use scoped CSS for style isolation.
          </p>
        </div>
        <div class="card-container">
          <PlayerCardTailwind 
            v-for="player in players" 
            :key="player.id"
            :player="player" 
          />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import PlayerCardScoped from '../components/PlayerCardScoped.vue'
import PlayerCardTailwind from '../components/PlayerCardTailwind.vue'

const players = ref([
  {
    id: 1,
    name: 'Connor McDavid',
    position: 'C',
    image: 'https://via.placeholder.com/64/667eea/ffffff?text=CM',
    goals: 32,
    assists: 45,
    points: 77
  },
  {
    id: 2,
    name: 'Nathan MacKinnon',
    position: 'C',
    image: 'https://via.placeholder.com/64/764ba2/ffffff?text=NM',
    goals: 28,
    assists: 52,
    points: 80
  },
  {
    id: 3,
    name: 'Auston Matthews',
    position: 'C',
    image: 'https://via.placeholder.com/64/667eea/ffffff?text=AM',
    goals: 41,
    assists: 18,
    points: 59
  }
])
</script>

<style scoped>
.demo-container {
  padding: 40px 20px;
  max-width: 1400px;
  margin: 0 auto;
  background: linear-gradient(135deg, #f5f7fa 0%, #c3cfe2 100%);
  min-height: 100vh;
}

.demo-header {
  text-align: center;
  margin-bottom: 50px;
}

.demo-title {
  font-size: 36px;
  font-weight: 700;
  color: #1f2937;
  margin: 0 0 10px 0;
}

.demo-subtitle {
  font-size: 18px;
  color: #6b7280;
  margin: 0 0 20px 0;
}

.back-link {
  display: inline-block;
  color: #667eea;
  text-decoration: none;
  font-weight: 500;
  transition: color 0.2s;
}

.back-link:hover {
  color: #5568d3;
  text-decoration: underline;
}

.demo-grid {
  display: grid;
  grid-template-columns: 1fr;
  gap: 60px;
}

@media (min-width: 1200px) {
  .demo-grid {
    grid-template-columns: 1fr 1fr;
  }
}

.demo-section {
  background: white;
  border-radius: 16px;
  padding: 30px;
  box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1);
}

.section-header {
  margin-bottom: 30px;
  padding-bottom: 20px;
  border-bottom: 2px solid #e5e7eb;
}

.section-header h2 {
  font-size: 24px;
  font-weight: 600;
  color: #1f2937;
  margin: 0 0 10px 0;
}

.section-description {
  font-size: 14px;
  color: #6b7280;
  line-height: 1.6;
  margin: 0;
}


.card-container {
  display: flex;
  flex-wrap: wrap;
  gap: 20px;
  justify-content: center;
}
</style>

