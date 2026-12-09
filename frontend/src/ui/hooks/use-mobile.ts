import * as React from 'react'

const MOBILE_QUERY = '(max-width: 767px)'

export function useIsMobile() {
  return React.useSyncExternalStore(
    (callback) => {
      const query = window.matchMedia(MOBILE_QUERY)
      query.addEventListener('change', callback)
      return () => query.removeEventListener('change', callback)
    },
    () => window.matchMedia(MOBILE_QUERY).matches,
    () => false,
  )
}
