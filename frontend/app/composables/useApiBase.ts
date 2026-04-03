export function useApiBase(): string {
  const config = useRuntimeConfig()
  const serverOnlyBase = config.apiBase as string | undefined
  if (import.meta.server && serverOnlyBase) {
    return serverOnlyBase
  }
  return config.public.apiBase as string
}
