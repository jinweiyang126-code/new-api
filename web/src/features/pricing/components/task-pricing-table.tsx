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

export function TaskPricingTable(props: TaskPricingTableProps) {
  const { t } = useTranslation()
  const thClass =
    'text-muted-foreground py-2 text-[10px] font-medium tracking-wider uppercase'
  const showSplit = props.summary.splitInputOutput
  const showSeconds = props.summary.usesSeconds
  const showImages = props.summary.usesImages
  const showResolution = props.summary.usesResolution

  return (
    <div className={cn('min-w-0', props.className)}>
      <StaticDataTable
        className='rounded-none border-0'
        tableClassName={props.compact ? 'text-xs' : 'text-sm'}
        headerRowClassName='hover:bg-transparent'
        data={props.summary.rows}
        getRowKey={(row, index) =>
          `${row.resolution || 'default'}-${index}`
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
        ]}
      />
      {showSeconds && (
        <p className='text-muted-foreground/40 mt-1.5 text-[10px]'>
          {t('Prices shown per second')}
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

        return (
          <span
            key={row.resolution || 'default'}
            className='text-muted-foreground whitespace-nowrap'
          >
            {label ? `${label} ` : null}
            <span className='text-foreground font-semibold'>{price}</span>
            <span className='text-muted-foreground/70'>/{unit}</span>
          </span>
        )
      })}
    </span>
  )
}
