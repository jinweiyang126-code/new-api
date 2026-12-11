/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/
import { DEFAULT_LOGO, DEFAULT_SYSTEM_NAME } from './constants'

export function resolveBrandName(_name?: string) {
  return DEFAULT_SYSTEM_NAME
}

export function resolveBrandLogo(_logo?: string) {
  return DEFAULT_LOGO
}

let currentFavicon = DEFAULT_LOGO
let browserColorScheme: MediaQueryList | undefined

export function refreshFaviconTheme() {
  applyFaviconToDom(currentFavicon)
}

export function applyFaviconToDom(url: string) {
  if (typeof document === 'undefined' || !url) return
  try {
    if (!browserColorScheme) {
      browserColorScheme = window.matchMedia('(prefers-color-scheme: dark)')
      browserColorScheme.addEventListener('change', refreshFaviconTheme)
    }
    currentFavicon = resolveBrandLogo(url)
    const themedUrl =
      currentFavicon === DEFAULT_LOGO &&
      !browserColorScheme.matches
        ? '/landing/alphast-mark-light.svg?v=04080A'
        : currentFavicon
    const next = new URL(themedUrl, window.location.href).href
    const existing =
      document.querySelectorAll<HTMLLinkElement>('link[rel~="icon"]')
    if (existing.length === 1 && existing[0].href === next) return
    const link = document.createElement('link')
    link.rel = 'icon'
    link.href = themedUrl
    existing.forEach((l) => l.remove())
    document.head.appendChild(link)
  } catch {
    // Ignore malformed URLs
  }
}
