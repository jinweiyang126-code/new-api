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
import { Copy, Download, ExternalLink, Eye } from 'lucide-react'
import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { Dialog } from '@/components/dialog'
import { Button } from '@/components/ui/button'
import { IconBadge } from '@/components/ui/icon-badge'
import { api } from '@/lib/api'

interface TaskResultPreviewDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  taskId: string
  resultUrl: string
  isImage: boolean
}

/** Platform proxy URLs require dashboard auth headers, so they must go through the api client. */
function getProxyPath(resultUrl: string, taskId: string): string | null {
  const suffix = `/v1/videos/${taskId}/content`
  try {
    const url = new URL(resultUrl, window.location.origin)
    return url.pathname.endsWith(suffix) ? suffix : null
  } catch {
    return null
  }
}

function saveBlob(blob: Blob, filename: string) {
  const objectUrl = URL.createObjectURL(blob)
  const anchor = document.createElement('a')
  anchor.href = objectUrl
  anchor.download = filename
  anchor.click()
  URL.revokeObjectURL(objectUrl)
}

export function TaskResultPreviewDialog(props: TaskResultPreviewDialogProps) {
  const { t } = useTranslation()
  const { open, taskId, resultUrl, isImage } = props
  const proxyPath = getProxyPath(resultUrl, taskId)
  const [proxyBlob, setProxyBlob] = useState<Blob | null>(null)
  const [proxyObjectUrl, setProxyObjectUrl] = useState('')
  const [loading, setLoading] = useState(false)
  const [hasError, setHasError] = useState(false)

  useEffect(() => {
    if (!open) return
    // eslint-disable-next-line react-hooks/set-state-in-effect
    setHasError(false)
    if (!proxyPath) return

    const controller = new AbortController()
    let objectUrl = ''
    setLoading(true)
    void api
      .get(proxyPath, {
        signal: controller.signal,
        responseType: 'blob',
        skipErrorHandler: true,
      } as Record<string, unknown>)
      .then((res) => {
        const blob = res.data as Blob
        objectUrl = URL.createObjectURL(blob)
        setProxyBlob(blob)
        setProxyObjectUrl(objectUrl)
      })
      .catch(() => {
        if (!controller.signal.aborted) setHasError(true)
      })
      .finally(() => {
        if (!controller.signal.aborted) setLoading(false)
      })

    return () => {
      controller.abort()
      if (objectUrl) URL.revokeObjectURL(objectUrl)
      setProxyBlob(null)
      setProxyObjectUrl('')
    }
  }, [open, proxyPath])

  const mediaSrc = proxyPath ? proxyObjectUrl : resultUrl
  const filename = `${taskId}.${isImage ? 'png' : 'mp4'}`

  const handleDownload = async () => {
    if (proxyBlob) {
      saveBlob(proxyBlob, filename)
      return
    }
    try {
      const res = await fetch(resultUrl)
      if (!res.ok) throw new Error(String(res.status))
      saveBlob(await res.blob(), filename)
    } catch {
      // Cross-origin CDNs often block fetch; let the browser open it instead.
      toast.error(t('Download failed. The link may have expired.'))
      window.open(resultUrl, '_blank', 'noopener,noreferrer')
    }
  }

  const renderMedia = () => {
    if (loading) {
      return (
        <span className='text-muted-foreground text-sm'>{t('Loading...')}</span>
      )
    }
    if (hasError || !mediaSrc) {
      return (
        <span className='text-destructive text-sm'>
          {t('Failed to load. The link may have expired.')}
        </span>
      )
    }
    if (isImage) {
      return (
        <img
          src={mediaSrc}
          alt={taskId}
          className='max-h-[60vh] w-auto object-contain'
          onError={() => setHasError(true)}
        />
      )
    }
    return (
      <video
        src={mediaSrc}
        controls
        playsInline
        className='max-h-[60vh] w-full'
        onError={() => setHasError(true)}
      />
    )
  }

  return (
    <Dialog
      open={open}
      onOpenChange={props.onOpenChange}
      title={
        <>
          <IconBadge tone='chart-4' size='sm'>
            <Eye />
          </IconBadge>
          {t('Preview')}
        </>
      }
      contentClassName='sm:max-w-2xl'
      titleClassName='flex items-center gap-2'
      contentHeight='auto'
      bodyClassName='space-y-4'
    >
      <div className='bg-muted/30 flex min-h-[200px] items-center justify-center overflow-hidden rounded-lg border'>
        {renderMedia()}
      </div>

      <div className='flex flex-wrap items-center justify-end gap-2'>
        {!proxyPath && (
          <>
            <Button
              variant='outline'
              size='sm'
              className='h-8 gap-1 text-xs'
              onClick={() => {
                navigator.clipboard.writeText(resultUrl)
                toast.success(t('Copied'))
              }}
            >
              <Copy className='h-3 w-3' />
              {t('Copy Link')}
            </Button>
            <Button
              variant='outline'
              size='sm'
              className='h-8 gap-1 text-xs'
              onClick={() =>
                window.open(resultUrl, '_blank', 'noopener,noreferrer')
              }
            >
              <ExternalLink className='h-3 w-3' />
              {t('Open in new tab')}
            </Button>
          </>
        )}
        <Button
          size='sm'
          className='h-8 gap-1 text-xs'
          disabled={loading || (!!proxyPath && !proxyBlob)}
          onClick={() => void handleDownload()}
        >
          <Download className='h-3 w-3' />
          {t('Download')}
        </Button>
      </div>
    </Dialog>
  )
}
