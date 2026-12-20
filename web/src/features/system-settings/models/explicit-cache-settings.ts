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

export function parseExplicitCacheModels(raw: string | undefined): string[] {
  if (!raw?.trim()) return []
  try {
    const parsed = JSON.parse(raw) as unknown
    if (!Array.isArray(parsed)) return []
    return [
      ...new Set(
        parsed
          .map((item) => String(item ?? '').trim())
          .filter((item) => item.length > 0)
      ),
    ].sort((a, b) => a.localeCompare(b))
  } catch {
    return []
  }
}

export function stringifyExplicitCacheModels(names: string[]): string {
  return JSON.stringify(
    [...new Set(names.map((name) => name.trim()).filter(Boolean))].sort((a, b) =>
      a.localeCompare(b)
    ),
    null,
    2
  )
}

export function isExplicitCacheListed(
  raw: string | undefined,
  modelName: string
): boolean {
  return parseExplicitCacheModels(raw).includes(modelName)
}
