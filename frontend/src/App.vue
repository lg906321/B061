<template>
  <div class="container">
    <h1>服务器时间同步与倒计时</h1>
    
    <div class="time-info">
      <div class="time-item">
        <span class="label">本地时间：</span>
        <span class="value">{{ localTime }}</span>
      </div>
      <div class="time-item">
        <span class="label">服务器时间：</span>
        <span class="value">{{ serverTime }}</span>
      </div>
      <div class="time-item">
        <span class="label">时钟偏差：</span>
        <span class="value">{{ clockOffset }} ms</span>
      </div>
    </div>

    <h2>活动列表</h2>
    <div class="events-container">
      <div v-for="event in events" :key="event.id" class="event-card" :class="getEventStatusClass(event)">
        <h3>{{ event.name }}</h3>
        <div class="event-status">
          <span class="status-badge" :class="getEventStatusClass(event)">
            {{ getEventStatusText(event) }}
          </span>
        </div>
        <div class="countdown">
          <span class="label">倒计时：</span>
          <span class="countdown-value">{{ getCountdownText(event) }}</span>
        </div>
        <div class="time-range">
          <div>开始：{{ formatTimestamp(event.startTime) }}</div>
          <div>结束：{{ formatTimestamp(event.endTime) }}</div>
        </div>
      </div>
    </div>

    <div v-if="events.length === 0" class="no-events">
      暂无活动
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'

const serverTime = ref('')
const localTime = ref('')
const clockOffset = ref(0)
const events = ref([])
let timeInterval = null
let hasEndedEvents = new Set()

async function fetchServerTime() {
  try {
    const response = await fetch('/api/time/now')
    const data = await response.json()
    const serverTimestamp = data.timestamp
    const localTimestamp = Date.now()
    
    clockOffset.value = serverTimestamp - localTimestamp
    updateTimeDisplay()
  } catch (error) {
    console.error('获取服务器时间失败:', error)
  }
}

async function fetchEvents() {
  try {
    const response = await fetch('/api/events')
    const data = await response.json()
    events.value = data
    hasEndedEvents.clear()
  } catch (error) {
    console.error('获取活动列表失败:', error)
  }
}

function getCurrentServerTime() {
  return Date.now() + clockOffset.value
}

function updateTimeDisplay() {
  const now = new Date()
  localTime.value = now.toLocaleString('zh-CN')
  
  const serverNow = new Date(getCurrentServerTime())
  serverTime.value = serverNow.toLocaleString('zh-CN')
}

function getEventStatus(event) {
  const now = getCurrentServerTime()
  
  if (now >= event.endTime) {
    return 'ended'
  } else if (now >= event.startTime) {
    return 'ongoing'
  } else {
    return 'upcoming'
  }
}

function getEventStatusText(event) {
  const status = getEventStatus(event)
  switch (status) {
    case 'ended': return '已结束'
    case 'ongoing': return '进行中'
    case 'upcoming': return '即将开始'
    default: return ''
  }
}

function getEventStatusClass(event) {
  return getEventStatus(event)
}

function getCountdownText(event) {
  const status = getEventStatus(event)
  const now = getCurrentServerTime()
  
  if (status === 'ended') {
    if (!hasEndedEvents.has(event.id)) {
      hasEndedEvents.add(event.id)
      setTimeout(() => {
        fetchEvents()
      }, 100)
    }
    return '活动已结束'
  }
  
  let targetTime
  if (status === 'ongoing') {
    targetTime = event.endTime
  } else {
    targetTime = event.startTime
  }
  
  const remaining = targetTime - now
  
  if (remaining <= 0) {
    return '0天 00:00:00'
  }
  
  const seconds = Math.floor(remaining / 1000)
  const days = Math.floor(seconds / 86400)
  const hours = Math.floor((seconds % 86400) / 3600)
  const minutes = Math.floor((seconds % 3600) / 60)
  const secs = seconds % 60
  
  return `${days}天 ${String(hours).padStart(2, '0')}:${String(minutes).padStart(2, '0')}:${String(secs).padStart(2, '0')}`
}

function formatTimestamp(timestamp) {
  const date = new Date(timestamp)
  return date.toLocaleString('zh-CN')
}

onMounted(async () => {
  await fetchServerTime()
  await fetchEvents()
  
  timeInterval = setInterval(() => {
    updateTimeDisplay()
  }, 1000)
})

onUnmounted(() => {
  if (timeInterval) {
    clearInterval(timeInterval)
  }
})
</script>

<style scoped>
.container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 20px;
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif;
}

h1 {
  text-align: center;
  color: #333;
  margin-bottom: 30px;
}

h2 {
  margin: 40px 0 20px;
  color: #444;
}

.time-info {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  padding: 20px;
  border-radius: 12px;
  margin-bottom: 30px;
  color: white;
  box-shadow: 0 4px 15px rgba(102, 126, 234, 0.3);
}

.time-item {
  display: flex;
  justify-content: space-between;
  margin: 10px 0;
  font-size: 16px;
}

.time-item .label {
  font-weight: 500;
}

.time-item .value {
  font-family: 'Courier New', monospace;
  font-weight: bold;
}

.events-container {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(350px, 1fr));
  gap: 20px;
}

.event-card {
  background: white;
  border-radius: 12px;
  padding: 20px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
  border: 2px solid #e0e0e0;
  transition: all 0.3s ease;
}

.event-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.15);
}

.event-card.ended {
  background: #f5f5f5;
  border-color: #e0e0e0;
}

.event-card.ongoing {
  border-color: #4caf50;
  background: linear-gradient(135deg, rgba(76, 175, 80, 0.05) 0%, rgba(76, 175, 80, 0.1) 100%);
}

.event-card.upcoming {
  border-color: #2196f3;
  background: linear-gradient(135deg, rgba(33, 150, 243, 0.05) 0%, rgba(33, 150, 243, 0.1) 100%);
}

.event-card h3 {
  margin: 0 0 15px 0;
  color: #333;
  font-size: 18px;
}

.event-status {
  margin-bottom: 15px;
}

.status-badge {
  padding: 4px 12px;
  border-radius: 20px;
  font-size: 12px;
  font-weight: bold;
  text-transform: uppercase;
}

.status-badge.ended {
  background: #e0e0e0;
  color: #666;
}

.status-badge.ongoing {
  background: #4caf50;
  color: white;
}

.status-badge.upcoming {
  background: #2196f3;
  color: white;
}

.countdown {
  background: #f8f9fa;
  padding: 15px;
  border-radius: 8px;
  margin-bottom: 15px;
}

.countdown .label {
  color: #666;
  font-size: 14px;
}

.countdown-value {
  display: block;
  font-size: 24px;
  font-weight: bold;
  color: #333;
  margin-top: 8px;
  font-family: 'Courier New', monospace;
}

.time-range {
  font-size: 13px;
  color: #777;
  line-height: 1.6;
}

.no-events {
  text-align: center;
  padding: 50px;
  color: #999;
  font-size: 16px;
}
</style>
