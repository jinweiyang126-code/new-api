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
import { useTranslation } from 'react-i18next'

import { StaticDataTable } from '@/components/data-table'
import { cn } from '@/lib/utils'

import { formatTaskUnitPrice } from '../lib/task-price-format'
import type { TaskPriceRow, TaskPricingSummary } from '../lib/task-price'

type TaskPricingTableProps = {
  summary: TaskPricingSummary
  compact?: boolean
  className?: string
}

function resolutionLabel(
  row: TaskPriceRow,
  t: (key: string) => string
): string {
  if (!row.resolution) return t('Default')
  if (row.resolution === 'Default') return t('Default')
  return row.resolution
}

function inputImagesLabel(
  label: string | null,
  t: (key: string, options?: Record<string, unknown>) => string
): string | null {
  if (!label) return null
  if (label.endsWith('+')) {
    return t('{{count}}+ input images', { count: Number(label.slice(0, -1)) })
  }
  if (label.includes('-')) {
    const [from, to] = label.split('-')
    return t('{{from}}-{{to}} input images', { from, to })
  }
  const count = Number(label)
  if (count === 1) return t('{{count}} input image', { count })
  return t('{{count}} input images', { count })
}

function sharedInputImageSurcharge(summary: TaskPricingSummary): number | null {
  const values = summary.rows
    .map((row) => row.perInputImage)
    .filter((value): value is number => value != null)
  if (values.length === 0) return null
  const first = values[0]
  return values.every((value) => Math.abs(value - first) <= 1e-9) ? first : null
}

export function TaskPricingTable(props: TaskPricingTableProps) {
  const { t } = useTranslation()
  const thClass =
    'text-muted-foreground py-2 text-[10px] font-medium tracking-wider uppercase'
  const showSplit = props.summary.splitInputOutput
  const showSeconds = props.summary.usesSeconds
  const showImages = props.summary.usesImages
  const showResolution = props.summary.usesResolution
  const showInputImageTiers = props.summary.usesInputImageTiers
  const showInputImageSurcharge = props.summary.usesInputImageSurcharge
  const sharedSurcharge = sharedInputImageSurcharge(props.summary)

  return (
    <div className={cn('min-w-0', props.className)}>
      <StaticDataTable
        className='rounded-none border-0'
        tableClassName={props.compact ? 'text-xs' : 'text-sm'}
        headerRowClassName='hover:bg-transparent'
        data={props.summary.rows}
        getRowKey={(row, index) =>
          `${row.resolution || 'default'}-${row.inputImages || 'image'}-${index}`
        }
        columns={[
          ...(showResolution
            ? [
                {
                  id: 'resolution',
                  header: t('Resolution'),
                  className: thClass,
                  cellClassName: 'py-2.5',
                  cell: (row: TaskPriceRow) => resolutionLabel(row, t),
                },
              ]
            : []),
          ...(showInputImageTiers
            ? [
                {
                  id: 'input-images',
                  header: t('Input images'),
                  className: thClass,
                  cellClassName: 'py-2.5',
                  cell: (row: TaskPriceRow) =>
                    inputImagesLabel(row.inputImages, t) || '-',
                },
              ]
            : []),
          ...(showSeconds && showSplit
            ? [
                {
                  id: 'input',
                  header: t('Input'),
                  className: `${thClass} text-right`,
                  cellClassName: 'py-2.5 text-right font-mono',
                  cell: (row: TaskPriceRow) =>
                    formatTaskUnitPrice(row.inputPerSecond),
                },
                {
                  id: 'output',
                  header: t('Output'),
                  className: `${thClass} text-right`,
                  cellClassName: 'py-2.5 text-right font-mono',
                  cell: (row: TaskPriceRow) =>
                    formatTaskUnitPrice(row.outputPerSecond ?? row.perSecond),
                },
              ]
            : []),
          ...(showSeconds && !showSplit
            ? [
                {
                  id: 'per-second',
                  header: t('Per second'),
                  className: `${thClass} text-right`,
                  cellClassName: 'py-2.5 text-right font-mono',
                  cell: (row: TaskPriceRow) =>
                    formatTaskUnitPrice(
                      row.perSecond ?? row.outputPerSecond ?? row.inputPerSecond
                    ),
                },
              ]
            : []),
          ...(showImages
            ? [
                {
                  id: 'per-image',
                  header: t('Per image'),
                  className: `${thClass} text-right`,
                  cellClassName: 'py-2.5 text-right font-mono',
                  cell: (row: TaskPriceRow) =>
                    formatTaskUnitPrice(row.perImage),
                },
              ]
            : []),
          ...(showInputImageSurcharge && sharedSurcharge == null
            ? [
                {
                  id: 'per-input-image',
                  header: t('Per input image'),
                  className: `${thClass} text-right`,
                  cellClassName: 'py-2.5 text-right font-mono',
                  cell: (row: TaskPriceRow) =>
                    formatTaskUnitPrice(row.perInputImage),
                },
              ]
            : []),
        ]}
      />
      {showSeconds && (
        <p className='text-muted-foreground/40 mt-1.5 text-[10px]'>
          {t('Prices shown per second')}
        </p>
      )}
      {showInputImageSurcharge && sharedSurcharge != null && (
        <p className='text-muted-foreground/70 mt-1.5 text-xs'>
          {t('Per input image')}:{' '}
          <span className='text-foreground font-mono font-semibold'>
            {formatTaskUnitPrice(sharedSurcharge)}
          </span>
        </p>
      )}
    </div>
  )
}

export function TaskPriceInline(props: {
  summary: TaskPricingSummary
  className?: string
}) {
  const { t } = useTranslation()
  const showSplit = props.summary.splitInputOutput
  const sharedSurcharge = sharedInputImageSurcharge(props.summary)

  return (
    <span
      className={cn(
        'flex min-w-0 flex-wrap items-baseline gap-x-2 gap-y-0.5',
        props.className
      )}
    >
      {props.summary.rows.map((row) => {
        const label = row.resolution
          ? row.resolution === 'Default'
            ? t('Default')
            : row.resolution
          : null
        const inputLabel = inputImagesLabel(row.inputImages, t)
        const perSecondValue =
          row.perSecond ?? row.outputPerSecond ?? row.inputPerSecond
        const price = showSplit
          ? `${formatTaskUnitPrice(row.inputPerSecond)}/${formatTaskUnitPrice(row.outputPerSecond)}`
          : perSecondValue != null
            ? formatTaskUnitPrice(perSecondValue)
            : formatTaskUnitPrice(row.perImage)
        const unit =
          perSecondValue != null || showSplit
            ? t('Per second')
            : t('Per image')
        const rowSurcharge =
          sharedSurcharge == null ? row.perInputImage : null

        return (
          <span
            key={`${row.resolution || 'default'}-${row.inputImages || 'image'}`}
            className='text-muted-foreground whitespace-nowrap'
          >
            {label ? `${label} ` : null}
            {inputLabel ? `${inputLabel} ` : null}
            <span className='text-foreground font-semibold'>{price}</span>
            <span className='text-muted-foreground/70'>/{unit}</span>
            {rowSurcharge != null ? (
              <>
                {' '}
                <span className='text-foreground font-semibold'>
                  {formatTaskUnitPrice(rowSurcharge)}
                </span>
                <span className='text-muted-foreground/70'>
                  /{t('Per input image')}
                </span>
              </>
            ) : null}
          </span>
        )
      })}
      {sharedSurcharge != null ? (
        <span className='text-muted-foreground whitespace-nowrap'>
          <span className='text-foreground font-semibold'>
            {formatTaskUnitPrice(sharedSurcharge)}
          </span>
          <span className='text-muted-foreground/70'>
            /{t('Per input image')}
          </span>
        </span>
      ) : null}
    </span>
  )
}
