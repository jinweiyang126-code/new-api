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
import type { ColumnDef } from '@tanstack/react-table'
import { Eye, Music } from 'lucide-react'
/* eslint-disable react-refresh/only-export-components */
import { useState, useMemo } from 'react'
import { useTranslation } from 'react-i18next'

import { StatusBadge } from '@/components/status-badge'
import { Avatar, AvatarFallback } from '@/components/ui/avatar'
import { getUserAvatarFallback, getUserAvatarStyle } from '@/lib/avatar'
import { formatTimestampToDate } from '@/lib/format'
import { cn } from '@/lib/utils'
import { useAuthStore } from '@/stores/auth-store'

import { TASK_ACTIONS, TASK_STATUS } from '../../constants'
import { taskActionMapper, taskStatusMapper } from '../../lib/mappers'
import type { TaskLog } from '../../types'
import {
  AudioPreviewDialog,
  type AudioClip,
} from '../dialogs/audio-preview-dialog'
import { FailReasonDialog } from '../dialogs/fail-reason-dialog'
import { TaskResultPreviewDialog } from '../dialogs/task-result-preview-dialog'
import { LogCostDisplay } from '../log-cost-display'
import { useUsageLogsContext } from '../usage-logs-provider'
import {
  createDurationColumn,
  createChannelColumn,
  createProgressColumn,
  createUpstreamSourceColumn,
} from './column-helpers'

function parseTaskData(data: unknown): unknown[] {
  if (Array.isArray(data)) return data
  if (typeof data === 'string') {
    try {
      const parsed = JSON.parse(data)
      return Array.isArray(parsed) ? parsed : []
    } catch {
      return []
    }
  }
  return []
}

function parseTaskDataObject(data: unknown): Record<string, unknown> | null {
  if (!data) return null
  let value: unknown = data
  if (typeof value === 'string') {
    const trimmed = value.trim()
    if (!trimmed) return null
    try {
      value = JSON.parse(trimmed)
    } catch {
      return null
    }
  }
  if (!value || typeof value !== 'object' || Array.isArray(value)) return null
  return value as Record<string, unknown>
}

function readErrorMessage(value: unknown): string {
  if (typeof value === 'string') {
    const trimmed = value.trim()
    return trimmed
  }
  if (!value || typeof value !== 'object' || Array.isArray(value)) return ''
  const obj = value as Record<string, unknown>
  for (const key of ['message', 'errorMessage', 'error_message', 'msg', 'reason']) {
    const nested = obj[key]
    if (typeof nested === 'string' && nested.trim()) return nested.trim()
  }
  return ''
}

/** Prefer API field; fall back to data.output.task_id when distinct from public task_id. */
function getUpstreamTaskId(log: TaskLog): string {
  const publicId = typeof log.task_id === 'string' ? log.task_id.trim() : ''
  const fromField =
    typeof log.upstream_task_id === 'string' ? log.upstream_task_id.trim() : ''
  if (fromField && fromField !== publicId) return fromField

  const root = parseTaskDataObject(log.data)
  if (!root) return ''

  const candidates: unknown[] = []
  const output = parseTaskDataObject(root.output)
  if (output) candidates.push(output.task_id)
  candidates.push(root.task_id)

  for (const value of candidates) {
    if (typeof value !== 'string') continue
    const id = value.trim()
    if (id && id !== publicId) return id
  }
  return ''
}

/** Display-only fallback when fail_reason is empty; does not change stored fail_reason. */
function getTaskFailDetail(log: TaskLog): string {
  const fromField = typeof log.fail_reason === 'string' ? log.fail_reason.trim() : ''
  if (fromField) return fromField

  const root = parseTaskDataObject(log.data)
  if (!root) return ''

  const candidates: unknown[] = [
    root.error,
    root.errorMessage,
    root.error_message,
    root.message,
    root.reason,
  ]

  const nestedData = parseTaskDataObject(root.data)
  if (nestedData) {
    candidates.push(
      nestedData.error,
      nestedData.errorMessage,
      nestedData.error_message,
      nestedData.message,
      nestedData.reason
    )
  }

  for (const candidate of candidates) {
    const message = readErrorMessage(candidate)
    if (message) return message
  }
  return ''
}

function AudioPreviewCell({ log }: { log: TaskLog }) {
  const { t } = useTranslation()
  const [open, setOpen] = useState(false)
  const clips = useMemo(() => {
    const data = parseTaskData(log.data)
    return data.filter(
      (c) =>
        c && typeof c === 'object' && (c as Record<string, unknown>).audio_url
    )
  }, [log.data])

  if (clips.length === 0) return null

  return (
    <>
      <button
        type='button'
        className='group flex items-center gap-1 text-left text-xs'
        onClick={() => setOpen(true)}
      >
        <Music className='text-muted-foreground size-3' />
        <span className='text-foreground leading-snug group-hover:underline'>
          {t('Click to preview audio')}
        </span>
      </button>
      <AudioPreviewDialog
        open={open}
        onOpenChange={setOpen}
        clips={clips as AudioClip[]}
      />
    </>
  )
}

export function useTaskLogsColumns(isAdmin: boolean): ColumnDef<TaskLog>[] {
  const { t } = useTranslation()
  const columns: ColumnDef<TaskLog>[] = [
    {
      accessorKey: 'submit_time',
      header: t('Submit Time'),
      cell: ({ row }) => {
        const log = row.original
        const submitTime = row.getValue('submit_time') as number

        return (
          <div className='flex min-w-0 flex-col gap-0.5'>
            <span className='truncate font-mono text-xs tabular-nums'>
              {formatTimestampToDate(submitTime, 'seconds')}
            </span>
            {log.finish_time ? (
              <span className='text-muted-foreground/60 truncate font-mono text-[11px] tabular-nums'>
                {formatTimestampToDate(log.finish_time, 'seconds')}
              </span>
            ) : (
              <span className='text-muted-foreground/50 text-[11px]'>-</span>
            )}
          </div>
        )
      },
      size: 180,
    },
  ]

  if (isAdmin) {
    columns.push(createChannelColumn<TaskLog>({ headerLabel: t('Channel') }), {
      id: 'user',
      header: t('User'),
      accessorFn: (row) => row.username || row.user_id,
      cell: function UserCell({ row }) {
        const { sensitiveVisible, setSelectedUserId, setUserInfoDialogOpen } =
          useUsageLogsContext()
        const log = row.original
        const displayName = log.username || String(log.user_id || '?')

        return (
          <button
            type='button'
            className='flex items-center gap-1.5 text-left'
            onClick={(e) => {
              e.stopPropagation()
              setSelectedUserId(log.user_id)
              setUserInfoDialogOpen(true)
            }}
          >
            <Avatar className='ring-border/60 size-6 ring-1 max-sm:hidden'>
              <AvatarFallback
                className={cn(
                  'text-[11px] font-semibold',
                  !sensitiveVisible && 'bg-muted text-muted-foreground'
                )}
                style={
                  sensitiveVisible ? getUserAvatarStyle(displayName) : undefined
                }
              >
                {sensitiveVisible ? getUserAvatarFallback(displayName) : '•'}
              </AvatarFallback>
            </Avatar>
            <span className='text-muted-foreground truncate text-sm hover:underline'>
              {sensitiveVisible ? displayName : '••••'}
            </span>
          </button>
        )
      },
    })
  }

  columns.push(
    createUpstreamSourceColumn<TaskLog>({ headerLabel: t('Upstream Source') })
  )

  columns.push(
    {
      accessorKey: 'task_id',
      header: t('Task ID'),
      cell: ({ row }) => {
        const log = row.original
        const taskId = row.getValue('task_id') as string
        const upstreamTaskId = getUpstreamTaskId(log)
        if (!taskId) {
          return <span className='text-muted-foreground/60 text-xs'>-</span>
        }
        return (
          <div className='flex max-w-[220px] flex-col gap-0.5'>
            <StatusBadge
              label={taskId}
              copyText={taskId}
              variant='neutral'
              size='sm'
              className='border-border/60 bg-muted/30 !text-foreground max-w-full truncate rounded-md border px-1.5 py-0.5 font-mono'
            />
            {upstreamTaskId ? (
              <StatusBadge
                label={upstreamTaskId}
                copyText={upstreamTaskId}
                variant='neutral'
                size='sm'
                className='border-border/40 bg-muted/10 text-muted-foreground max-w-full truncate rounded-md border px-1.5 py-0.5 font-mono text-[11px]'
                title={`${t('Upstream Task ID')}: ${upstreamTaskId}`}
              />
            ) : null}
            <span className='text-muted-foreground/60 truncate text-[11px]'>
              {t(log.platform)} · {t(taskActionMapper.getLabel(log.action))}
            </span>
          </div>
        )
      },
      meta: { mobileTitle: true },
    },
    createDurationColumn<TaskLog>({
      submitTimeKey: 'submit_time',
      finishTimeKey: 'finish_time',
      unit: 'seconds',
      headerLabel: t('Duration'),
      warningThresholdSec: 300,
    }),
    {
      accessorKey: 'status',
      header: t('Status'),
      cell: ({ row }) => {
        const status = row.getValue('status') as string
        return (
          <StatusBadge
            label={t(taskStatusMapper.getLabel(status, status || 'Submitting'))}
            variant={taskStatusMapper.getVariant(status)}
            size='sm'
            copyable={false}
            className='-ml-1.5'
          />
        )
      },
    },
    createProgressColumn<TaskLog>({ headerLabel: t('Progress') }),
    {
      accessorKey: 'quota',
      header: t('Cost'),
      cell: ({ row }) => {
        const quota = Number(row.getValue('quota') ?? row.original.quota ?? 0)
        if (!Number.isFinite(quota) || quota <= 0) {
          return <span className='text-muted-foreground/60 text-xs'>-</span>
        }
        return <LogCostDisplay quota={quota} other={null} />
      },
      size: 120,
    },
    {
      accessorKey: 'fail_reason',
      header: t('Details'),
      cell: function DetailsCell({ row }) {
        const log = row.original
        const failDetail = getTaskFailDetail(log)
        const status = log.status
        const [dialogOpen, setDialogOpen] = useState(false)
        const [previewOpen, setPreviewOpen] = useState(false)
        const currentUserId = useAuthStore((s) => s.auth.user?.id)

        const isSunoSuccess =
          log.platform === 'suno' && status === TASK_STATUS.SUCCESS
        if (isSunoSuccess) {
          const data = parseTaskData(log.data)
          if (
            data.some(
              (c) =>
                c &&
                typeof c === 'object' &&
                (c as Record<string, unknown>).audio_url
            )
          ) {
            return <AudioPreviewCell log={log} />
          }
        }

        const isMediaTask =
          log.action === TASK_ACTIONS.GENERATE ||
          log.action === TASK_ACTIONS.TEXT_GENERATE ||
          log.action === TASK_ACTIONS.FIRST_TAIL_GENERATE ||
          log.action === TASK_ACTIONS.REFERENCE_GENERATE ||
          log.action === TASK_ACTIONS.REMIX_GENERATE ||
          log.action === TASK_ACTIONS.IMAGE_GENERATE
        const isSuccess = status === TASK_STATUS.SUCCESS
        const resultUrl =
          typeof log.result_url === 'string' ? log.result_url.trim() : ''
        const isOwner = currentUserId != null && log.user_id === currentUserId

        if (isSuccess && isMediaTask && resultUrl && isOwner) {
          return (
            <>
              <button
                type='button'
                className='group flex items-center gap-1 text-left text-xs'
                onClick={() => setPreviewOpen(true)}
              >
                <Eye className='text-muted-foreground size-3' />
                <span className='text-foreground leading-snug group-hover:underline'>
                  {t('Preview')} / {t('Download')}
                </span>
              </button>
              <TaskResultPreviewDialog
                open={previewOpen}
                onOpenChange={setPreviewOpen}
                taskId={log.task_id}
                resultUrl={resultUrl}
                isImage={log.action === TASK_ACTIONS.IMAGE_GENERATE}
              />
            </>
          )
        }

        if (!failDetail || isSuccess) {
          return <span className='text-muted-foreground/60 text-xs'>-</span>
        }

        return (
          <>
            <button
              type='button'
              className='group flex max-w-[200px] items-center gap-1 text-left text-xs'
              onClick={() => setDialogOpen(true)}
              title={t('Click to view full error message')}
            >
              <span className='truncate leading-snug text-red-600 group-hover:underline dark:text-red-400'>
                {failDetail}
              </span>
            </button>
            <FailReasonDialog
              failReason={failDetail}
              open={dialogOpen}
              onOpenChange={setDialogOpen}
            />
          </>
        )
      },
      size: 200,
      maxSize: 220,
    }
  )

  return columns
}
