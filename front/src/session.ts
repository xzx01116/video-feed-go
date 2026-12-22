import { ref } from 'vue'
import type { Account } from './api/account'

export const currentAccount = ref<Account | null>(null)
