<template>
  <div class="player-card-alt">
    <div class="player-header-alt">
      <img 
        :src="player.image" 
        :alt="player.name" 
        class="player-image-alt" 
      />
      <div class="player-info-alt">
        <h3 class="player-name-alt">{{ player.name }}</h3>
        <span class="player-position-alt">{{ player.position }}</span>
      </div>
    </div>
    <div class="player-stats-alt">
      <div class="stat-item-alt">
        <span class="stat-label-alt">Goals</span>
        <span class="stat-value-alt">{{ player.goals }}</span>
      </div>
      <div class="stat-item-alt">
        <span class="stat-label-alt">Assists</span>
        <span class="stat-value-alt">{{ player.assists }}</span>
      </div>
      <div class="stat-item-alt">
        <span class="stat-label-alt">Points</span>
        <span class="stat-value-alt stat-highlight-alt">{{ player.points }}</span>
      </div>
    </div>
    <button class="add-button-alt">Add to Team</button>
  </div>
</template>

<script setup>
defineProps({
  player: {
    type: Object,
    required: true
  }
})
</script>

<style scoped>
.player-card-alt {
  background: white;
  border-radius: 12px;
  padding: 20px;
  box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1);
  transition: transform 0.2s, box-shadow 0.2s;
  max-width: 300px;
}

.player-card-alt:hover {
  transform: translateY(-4px);
  box-shadow: 0 8px 12px rgba(0, 0, 0, 0.15);
}

.player-header-alt {
  display: flex;
  align-items: center;
  gap: 16px;
  margin-bottom: 20px;
  padding-bottom: 16px;
  border-bottom: 1px solid #e5e7eb;
}

.player-image-alt {
  width: 64px;
  height: 64px;
  border-radius: 50%;
  object-fit: cover;
  border: 2px solid #667eea;
}

.player-info-alt {
  flex: 1;
}

.player-name-alt {
  font-size: 18px;
  font-weight: 600;
  color: #1f2937;
  margin: 0 0 4px 0;
}

.player-position-alt {
  font-size: 14px;
  color: #6b7280;
  text-transform: uppercase;
  letter-spacing: 0.5px;
}

.player-stats-alt {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 12px;
  margin-bottom: 20px;
}

.stat-item-alt {
  text-align: center;
  padding: 12px;
  background: #f9fafb;
  border-radius: 8px;
}

.stat-label-alt {
  display: block;
  font-size: 12px;
  color: #6b7280;
  margin-bottom: 4px;
  text-transform: uppercase;
}

.stat-value-alt {
  display: block;
  font-size: 20px;
  font-weight: 700;
  color: #1f2937;
}

.stat-highlight-alt {
  color: #667eea;
}

.add-button-alt {
  width: 100%;
  padding: 12px;
  background: #667eea;
  color: white;
  border: none;
  border-radius: 8px;
  font-size: 16px;
  font-weight: 600;
  cursor: pointer;
  transition: background 0.2s;
}

.add-button-alt:hover {
  background: #5568d3;
}

.add-button-alt:active {
  transform: scale(0.98);
}
</style>
