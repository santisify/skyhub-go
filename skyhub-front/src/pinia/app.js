import { defineStore } from 'pinia'
import { ref } from 'vue'
import { getUnreadCount } from '@/api/message'

export const useAppStore = defineStore('app', () => {
  const unreadCount = ref(0)

  async function fetchUnreadCount() {
    try {
      const res = await getUnreadCount()
      unreadCount.value = res.data.unread_count || 0
    } catch (e) { /* 静默 */ }
  }

  return { unreadCount, fetchUnreadCount }
})
