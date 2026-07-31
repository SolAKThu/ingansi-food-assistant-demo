import { computed, ref } from 'vue'
import { defineStore } from 'pinia'

export interface AppTag {
  title: string
  path: string
  closable: boolean
}

const TAGS_KEY = 'food_admin_tags'
const HOME_TAG: AppTag = { title: '工作台', path: '/admin/overview', closable: false }

function restoreTags(): AppTag[] {
  const raw = localStorage.getItem(TAGS_KEY)
  if (!raw) return [HOME_TAG]
  try {
    const parsed = JSON.parse(raw) as AppTag[]
    const valid = parsed.filter((tag) => Boolean(tag.path) && Boolean(tag.title))
    return valid.length ? valid.map((tag) => ({ ...tag, closable: tag.path !== HOME_TAG.path })) : [HOME_TAG]
  } catch {
    return [HOME_TAG]
  }
}

export const useTagsStore = defineStore('tags', () => {
  const tags = ref<AppTag[]>(restoreTags())
  const activePath = ref(HOME_TAG.path)
  const activeTag = computed(() => tags.value.find((tag) => tag.path === activePath.value) || HOME_TAG)

  function persist(): void {
    localStorage.setItem(TAGS_KEY, JSON.stringify(tags.value))
  }

  function open(tag: AppTag): void {
    if (!tags.value.some((item) => item.path === tag.path)) tags.value.push(tag)
    activePath.value = tag.path
    persist()
  }

  function close(path: string): string {
    if (tags.value.length === 1) return tags.value[0].path
    const index = tags.value.findIndex((tag) => tag.path === path)
    if (index < 0 || !tags.value[index].closable) return activePath.value
    tags.value.splice(index, 1)
    if (activePath.value === path) activePath.value = tags.value[Math.max(0, index - 1)].path
    persist()
    return activePath.value
  }

  function closeOthers(path: string): string {
    const target = tags.value.find((tag) => tag.path === path) || HOME_TAG
    tags.value = target.path === HOME_TAG.path ? [HOME_TAG] : [HOME_TAG, { ...target, closable: true }]
    activePath.value = target.path
    persist()
    return activePath.value
  }

  return { tags, activePath, activeTag, open, close, closeOthers }
})
