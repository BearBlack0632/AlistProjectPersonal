import { defineStore } from 'pinia'
import { ref } from 'vue'
import type { AlistFile } from '@/types'

export const useFilesStore = defineStore('files', () => {
  const files = ref<AlistFile[]>([])
  const currentPath = ref('/')
  const loading = ref(false)
  const total = ref(0)
  const page = ref(1)
  const pageSize = ref(50)

  function setFiles(f: AlistFile[]) {
    files.value = f
  }

  function setCurrentPath(p: string) {
    currentPath.value = p
  }

  function setLoading(l: boolean) {
    loading.value = l
  }

  function setTotal(t: number) {
    total.value = t
  }

  function setPage(p: number) {
    page.value = p
  }

  function reset() {
    files.value = []
    currentPath.value = '/'
    loading.value = false
    total.value = 0
    page.value = 1
  }

  return { files, currentPath, loading, total, page, pageSize, setFiles, setCurrentPath, setLoading, setTotal, setPage, reset }
})
