import { NetForgeClient } from '@netforge/api-client'

const baseURL = import.meta.env.VITE_API_URL || ''

export const api = new NetForgeClient(baseURL)
