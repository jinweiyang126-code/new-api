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
import { useQuery } from '@tanstack/react-query'
import {
  Code2,
  Download,
  Eye,
  FileJson,
  FileSpreadsheet,
  RotateCcw,
  Save,
} from 'lucide-react'
import {
  memo,
  useCallback,
  useEffect,
  useRef,
  useState,
  type ChangeEvent,
} from 'react'
import type { UseFormReturn } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { JsonCodeEditor } from '@/components/json-code-editor'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import {
  Form,
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Switch } from '@/components/ui/switch'
import { Textarea } from '@/components/ui/textarea'
import { getEnabledModels } from '@/features/channels/api'

import {
  SettingsForm,
  SettingsSwitchContent,
  SettingsSwitchItem,
} from '../components/settings-form-layout'
import {
  countAppliedPricingEntries,
  mergeMioRouterPricingImport,
  parseMioRouterPricingImport,
  stringifyPricingMap,
  stringifyStringMap,
  type MioRouterPricingImport,
} from './miorouter-pricing-import'
import {
  ModelRatioVisualEditor,
  type ModelRatioVisualEditorHandle,
} from './model-ratio-visual-editor'
import {
  downloadPricingCsv,
  parsePricingCsv,
  pricingMapsToCsv,
} from './pricing-csv'
import {
  parseExplicitCacheModels,
  stringifyExplicitCacheModels,
} from './explicit-cache-settings'

function parseNumberMapJson(raw: string | undefined): Record<string, number> {
  if (!raw?.trim()) return {}
  try {
    const parsed = JSON.parse(raw) as unknown
    if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
      return {}
    }
    const out: Record<string, number> = {}
    for (const [k, v] of Object.entries(parsed as Record<string, unknown>)) {
      const n = typeof v === 'number' ? v : Number.parseFloat(String(v))
      if (Number.isFinite(n)) out[k] = n
    }
    return out
  } catch {
    return {}
  }
}

function parseStringMapJson(raw: string | undefined): Record<string, string> {
  if (!raw?.trim()) return {}
  try {
    const parsed = JSON.parse(raw) as unknown
    if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
      return {}
    }
    const out: Record<string, string> = {}
    for (const [k, v] of Object.entries(parsed as Record<string, unknown>)) {
      if (v == null) continue
      const s = String(v).trim()
      if (s) out[k] = s
    }
    return out
  } catch {
    return {}
  }
}

type ModelFormValues = {
  ModelPrice: string
  ModelRatio: string
  CacheRatio: string
  CreateCacheRatio: string
  ExplicitCacheModels: string
  ExplicitCacheRatio: string
  CompletionRatio: string
  ImageRatio: string
  AudioRatio: string
  AudioCompletionRatio: string
  ExposeRatioEnabled: boolean
  BillingMode: string
  BillingExpr: string
}

type ModelRatioFormProps = {
  form: UseFormReturn<ModelFormValues>
  savedValues: ModelFormValues
  onSave: (values: ModelFormValues) => Promise<void>
  onReset: () => void
  isSaving: boolean
  isResetting: boolean
  variant?: 'default' | 'unset'
}

type ModelJsonFieldName =
  | 'ModelPrice'
  | 'ModelRatio'
  | 'CacheRatio'
  | 'CreateCacheRatio'
  | 'ExplicitCacheModels'
  | 'ExplicitCacheRatio'
  | 'CompletionRatio'
  | 'ImageRatio'
  | 'AudioRatio'
  | 'AudioCompletionRatio'

const modelJsonFields: Array<{
  name: ModelJsonFieldName
  labelKey: string
  descriptionKey: string
}> = [
  {
    name: 'ModelPrice',
    labelKey: 'Model fixed pricing',
    descriptionKey:
      'JSON map of model → USD cost per request. Takes precedence over ratio based billing.',
  },
  {
    name: 'ModelRatio',
    labelKey: 'Model ratio',
    descriptionKey: 'JSON map of model → multiplier applied to quota billing.',
  },
  {
    name: 'CacheRatio',
    labelKey: 'Prompt cache ratio',
    descriptionKey: 'Optional ratio used when upstream cache hits occur.',
  },
  {
    name: 'CreateCacheRatio',
    labelKey: 'Create cache ratio',
    descriptionKey:
      'Ratio applied when creating cache entries for supported models.',
  },
  {
    name: 'ExplicitCacheModels',
    labelKey: 'Explicit cache models',
    descriptionKey:
      'JSON array of model names that may use explicit cache. Other models keep implicit cache billing.',
  },
  {
    name: 'ExplicitCacheRatio',
    labelKey: 'Explicit cache hit ratio',
    descriptionKey:
      'JSON map of model → explicit cache hit ratio. Required for models on the explicit cache list.',
  },
  {
    name: 'CompletionRatio',
    labelKey: 'Completion ratio',
    descriptionKey:
      'Applies to custom completion endpoints. JSON map of model → ratio.',
  },
  {
    name: 'ImageRatio',
    labelKey: 'Image ratio',
    descriptionKey: 'Configure per-model ratio for image inputs or outputs.',
  },
  {
    name: 'AudioRatio',
    labelKey: 'Audio ratio',
    descriptionKey:
      'Ratio applied to audio inputs where supported by the upstream model.',
  },
  {
    name: 'AudioCompletionRatio',
    labelKey: 'Audio completion ratio',
    descriptionKey: 'Ratio applied to audio completions for streaming models.',
  },
]

function ModelJsonTextareaField(props: {
  form: UseFormReturn<ModelFormValues>
  name: ModelJsonFieldName
  label: string
  description: string
}) {
  return (
    <FormField
      control={props.form.control}
      name={props.name}
      render={({ field }) => (
        <FormItem className='flex min-w-0 flex-col gap-2'>
          <FormLabel>{props.label}</FormLabel>
          <FormControl>
            <JsonCodeEditor
              value={field.value}
              onChange={(value) => field.onChange(value)}
              name={field.name}
              onBlur={field.onBlur}
              textareaRef={field.ref}
            />
          </FormControl>
          <FormDescription className='text-xs leading-5'>
            {props.description}
          </FormDescription>
          <FormMessage />
        </FormItem>
      )}
    />
  )
}

export const ModelRatioForm = memo(function ModelRatioForm({
  form,
  savedValues,
  onSave,
  onReset,
  isSaving,
  isResetting,
  variant = 'default',
}: ModelRatioFormProps) {
  const { t } = useTranslation()
  const isUnsetVariant = variant === 'unset'
  const [editMode, setEditMode] = useState<'visual' | 'json'>('visual')
  const [importOpen, setImportOpen] = useState(false)
  const [importDraft, setImportDraft] = useState('')
  const [importCsvOpen, setImportCsvOpen] = useState(false)
  const [importCsvDraft, setImportCsvDraft] = useState('')
  const [importOverwrite, setImportOverwrite] = useState(true)
  const csvFileInputRef = useRef<HTMLInputElement>(null)
  const visualEditorRef = useRef<ModelRatioVisualEditorHandle>(null)

  const enabledModelsQuery = useQuery({
    queryKey: ['enabled-models'],
    queryFn: getEnabledModels,
    enabled: isUnsetVariant,
  })

  const enabledModelsError = isUnsetVariant
    ? enabledModelsQuery.isError ||
      (enabledModelsQuery.data !== undefined &&
        !enabledModelsQuery.data.success)
    : false
  const enabledModelsErrorMessage = enabledModelsQuery.data?.message

  useEffect(() => {
    if (!enabledModelsError) return
    toast.error(enabledModelsErrorMessage || t('Failed to load enabled models'))
  }, [enabledModelsError, enabledModelsErrorMessage, t])

  const handleFieldChange = useCallback(
    (field: keyof ModelFormValues, value: string) => {
      form.setValue(field, value, {
        shouldValidate: true,
        shouldDirty: true,
      })
    },
    [form]
  )

  const toggleEditMode = useCallback(() => {
    setEditMode((prev) => (prev === 'visual' ? 'json' : 'visual'))
  }, [])

  const handleSave = useCallback(async () => {
    if (editMode === 'visual') {
      const committed = await visualEditorRef.current?.commitOpenEditor()
      if (committed === false) return
    }

    await form.handleSubmit(onSave)()
  }, [editMode, form, onSave])

  const applyPricingImportDraft = useCallback(
    (draft: MioRouterPricingImport) => {
      const merged = mergeMioRouterPricingImport(
        draft,
        {
          modelPriceJson: form.getValues('ModelPrice'),
          modelRatioJson: form.getValues('ModelRatio'),
          completionRatioJson: form.getValues('CompletionRatio'),
          cacheRatioJson: form.getValues('CacheRatio'),
          createCacheRatioJson: form.getValues('CreateCacheRatio'),
          explicitCacheModelsJson: form.getValues('ExplicitCacheModels'),
          explicitCacheRatioJson: form.getValues('ExplicitCacheRatio'),
          imageRatioJson: form.getValues('ImageRatio'),
          audioRatioJson: form.getValues('AudioRatio'),
          audioCompletionRatioJson: form.getValues('AudioCompletionRatio'),
          billingModeJson: form.getValues('BillingMode'),
          billingExprJson: form.getValues('BillingExpr'),
        },
        { overwrite: importOverwrite }
      )
      const setNum = (
        field:
          | 'ModelPrice'
          | 'ModelRatio'
          | 'CompletionRatio'
          | 'CacheRatio'
          | 'CreateCacheRatio'
          | 'ExplicitCacheRatio'
          | 'ImageRatio'
          | 'AudioRatio'
          | 'AudioCompletionRatio',
        value: Record<string, number>
      ) => {
        form.setValue(field, stringifyPricingMap(value), {
          shouldDirty: true,
          shouldValidate: true,
        })
      }
      setNum('ModelPrice', merged.modelPrice)
      setNum('ModelRatio', merged.modelRatio)
      setNum('CompletionRatio', merged.completionRatio)
      setNum('CacheRatio', merged.cacheRatio)
      setNum('CreateCacheRatio', merged.createCacheRatio)
      setNum('ExplicitCacheRatio', merged.explicitCacheRatio)
      form.setValue(
        'ExplicitCacheModels',
        stringifyExplicitCacheModels(merged.explicitCacheModels),
        {
          shouldDirty: true,
          shouldValidate: true,
        }
      )
      setNum('ImageRatio', merged.imageRatio)
      setNum('AudioRatio', merged.audioRatio)
      setNum('AudioCompletionRatio', merged.audioCompletionRatio)
      form.setValue('BillingMode', stringifyStringMap(merged.billingMode), {
        shouldDirty: true,
        shouldValidate: true,
      })
      form.setValue('BillingExpr', stringifyStringMap(merged.billingExpr), {
        shouldDirty: true,
        shouldValidate: true,
      })
      const total = countAppliedPricingEntries(merged.applied)
      toast.success(
        t('Imported {{count}} pricing entries (save to apply)', {
          count: total,
        })
      )
      return total
    },
    [form, importOverwrite, t]
  )

  const handleImportMioRouterPricing = useCallback(() => {
    try {
      const draft = parseMioRouterPricingImport(importDraft)
      applyPricingImportDraft(draft)
      setImportOpen(false)
      setImportDraft('')
    } catch (error) {
      toast.error(
        error instanceof Error ? error.message : t('Invalid pricing JSON')
      )
    }
  }, [applyPricingImportDraft, importDraft, t])

  const handleImportPricingCsv = useCallback(() => {
    try {
      const draft = parsePricingCsv(importCsvDraft)
      applyPricingImportDraft(draft)
      setImportCsvOpen(false)
      setImportCsvDraft('')
    } catch (error) {
      toast.error(
        error instanceof Error ? error.message : t('Invalid pricing CSV')
      )
    }
  }, [applyPricingImportDraft, importCsvDraft, t])

  const handleExportPricingCsv = useCallback(() => {
    const csv = pricingMapsToCsv({
      modelPrice: parseNumberMapJson(form.getValues('ModelPrice')),
      modelRatio: parseNumberMapJson(form.getValues('ModelRatio')),
      completionRatio: parseNumberMapJson(form.getValues('CompletionRatio')),
      cacheRatio: parseNumberMapJson(form.getValues('CacheRatio')),
      createCacheRatio: parseNumberMapJson(form.getValues('CreateCacheRatio')),
      explicitCacheModels: parseExplicitCacheModels(
        form.getValues('ExplicitCacheModels')
      ),
      explicitCacheRatio: parseNumberMapJson(
        form.getValues('ExplicitCacheRatio')
      ),
      imageRatio: parseNumberMapJson(form.getValues('ImageRatio')),
      audioRatio: parseNumberMapJson(form.getValues('AudioRatio')),
      audioCompletionRatio: parseNumberMapJson(
        form.getValues('AudioCompletionRatio')
      ),
      billingMode: parseStringMapJson(form.getValues('BillingMode')),
      billingExpr: parseStringMapJson(form.getValues('BillingExpr')),
    })
    const stamp = new Date().toISOString().slice(0, 10)
    downloadPricingCsv(csv, `model-pricing-${stamp}.csv`)
    toast.success(t('Exported pricing CSV'))
  }, [form, t])

  const handleCsvFileSelected = useCallback(
    (event: ChangeEvent<HTMLInputElement>) => {
      const file = event.target.files?.[0]
      event.target.value = ''
      if (!file) return
      const reader = new FileReader()
      reader.onload = () => {
        const text = typeof reader.result === 'string' ? reader.result : ''
        setImportCsvDraft(text)
      }
      reader.onerror = () => {
        toast.error(t('Failed to read CSV file'))
      }
      reader.readAsText(file)
    },
    [t]
  )

  return (
    <div className='space-y-6'>
      <Dialog open={importOpen} onOpenChange={setImportOpen}>
        <DialogContent className='max-w-2xl'>
          <DialogHeader>
            <DialogTitle>{t('Import pricing JSON')}</DialogTitle>
            <DialogDescription>
              {t(
                'Paste a pricing import JSON (e.g. docs/testing/miorouter-mtree-pricing-import.json or happywan-official-pricing-import.json). Merges ModelPrice / ModelRatio / CompletionRatio / CacheRatio / CreateCacheRatio / ImageRatio / AudioRatio / AudioCompletionRatio / BillingMode / BillingExpr; video models typically use tiered_expr. Click Save afterward.'
              )}
            </DialogDescription>
          </DialogHeader>
          <Textarea
            value={importDraft}
            onChange={(event) => setImportDraft(event.target.value)}
            rows={14}
            className='font-mono text-xs'
            placeholder='{ "model_price": { ... }, "billing_expr": { ... } }'
          />
          <div className='flex items-center justify-between gap-3'>
            <span className='text-muted-foreground text-sm'>
              {t('Overwrite existing keys')}
            </span>
            <Switch
              checked={importOverwrite}
              onCheckedChange={setImportOverwrite}
            />
          </div>
          <DialogFooter>
            <Button
              type='button'
              variant='outline'
              onClick={() => setImportOpen(false)}
            >
              {t('Cancel')}
            </Button>
            <Button type='button' onClick={handleImportMioRouterPricing}>
              {t('Merge into editor')}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
      <Dialog open={importCsvOpen} onOpenChange={setImportCsvOpen}>
        <DialogContent className='max-w-2xl'>
          <DialogHeader>
            <DialogTitle>{t('Import pricing CSV')}</DialogTitle>
            <DialogDescription>
              {t(
                'Paste CSV or choose a .csv file. Columns: model, model_price, model_ratio, completion_ratio, cache_ratio, create_cache_ratio, image_ratio, audio_ratio, audio_completion_ratio, billing_mode, billing_expr, notes. Empty cells leave existing values. Click Save afterward.'
              )}
            </DialogDescription>
          </DialogHeader>
          <div className='flex flex-wrap items-center gap-2'>
            <input
              ref={csvFileInputRef}
              type='file'
              accept='.csv,text/csv'
              className='hidden'
              onChange={handleCsvFileSelected}
            />
            <Button
              type='button'
              variant='outline'
              size='sm'
              onClick={() => csvFileInputRef.current?.click()}
            >
              {t('Choose CSV file')}
            </Button>
          </div>
          <Textarea
            value={importCsvDraft}
            onChange={(event) => setImportCsvDraft(event.target.value)}
            rows={14}
            className='font-mono text-xs'
            placeholder='model,model_price,model_ratio,completion_ratio,cache_ratio,create_cache_ratio,image_ratio,audio_ratio,audio_completion_ratio,billing_mode,billing_expr,notes'
          />
          <div className='flex items-center justify-between gap-3'>
            <span className='text-muted-foreground text-sm'>
              {t('Overwrite existing keys')}
            </span>
            <Switch
              checked={importOverwrite}
              onCheckedChange={setImportOverwrite}
            />
          </div>
          <DialogFooter>
            <Button
              type='button'
              variant='outline'
              onClick={() => setImportCsvOpen(false)}
            >
              {t('Cancel')}
            </Button>
            <Button type='button' onClick={handleImportPricingCsv}>
              {t('Merge into editor')}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
      {!isUnsetVariant && (
        <div className='flex flex-wrap justify-end gap-2'>
          <Button
            type='button'
            variant='outline'
            size='sm'
            onClick={handleExportPricingCsv}
          >
            <Download data-icon='inline-start' />
            {t('Export CSV')}
          </Button>
          <Button
            type='button'
            variant='outline'
            size='sm'
            onClick={() => setImportCsvOpen(true)}
          >
            <FileSpreadsheet data-icon='inline-start' />
            {t('Import pricing CSV')}
          </Button>
          <Button
            type='button'
            variant='outline'
            size='sm'
            onClick={() => setImportOpen(true)}
          >
            <FileJson data-icon='inline-start' />
            {t('Import pricing JSON')}
          </Button>
          <Button
            type='button'
            variant='destructive'
            size='sm'
            onClick={onReset}
            disabled={isResetting}
          >
            <RotateCcw data-icon='inline-start' />
            {t('Reset prices')}
          </Button>
          {editMode === 'json' && (
            <Button
              type='button'
              size='sm'
              onClick={handleSave}
              disabled={isSaving}
            >
              <Save data-icon='inline-start' />
              {isSaving ? t('Saving...') : t('Save model prices')}
            </Button>
          )}
          <Button variant='outline' size='sm' onClick={toggleEditMode}>
            {editMode === 'visual' ? (
              <>
                <Code2 className='mr-2 h-4 w-4' />
                {t('Switch to JSON')}
              </>
            ) : (
              <>
                <Eye className='mr-2 h-4 w-4' />
                {t('Switch to Visual')}
              </>
            )}
          </Button>
        </div>
      )}

      <Form {...form}>
        {editMode === 'visual' ? (
          <div className='space-y-6'>
            <ModelRatioVisualEditor
              ref={visualEditorRef}
              savedModelPrice={savedValues.ModelPrice}
              savedModelRatio={savedValues.ModelRatio}
              savedCacheRatio={savedValues.CacheRatio}
              savedCreateCacheRatio={savedValues.CreateCacheRatio}
              savedExplicitCacheModels={savedValues.ExplicitCacheModels}
              savedExplicitCacheRatio={savedValues.ExplicitCacheRatio}
              savedCompletionRatio={savedValues.CompletionRatio}
              savedImageRatio={savedValues.ImageRatio}
              savedAudioRatio={savedValues.AudioRatio}
              savedAudioCompletionRatio={savedValues.AudioCompletionRatio}
              savedBillingMode={savedValues.BillingMode}
              savedBillingExpr={savedValues.BillingExpr}
              modelPrice={form.watch('ModelPrice')}
              modelRatio={form.watch('ModelRatio')}
              cacheRatio={form.watch('CacheRatio')}
              createCacheRatio={form.watch('CreateCacheRatio')}
              explicitCacheModels={form.watch('ExplicitCacheModels')}
              explicitCacheRatio={form.watch('ExplicitCacheRatio')}
              completionRatio={form.watch('CompletionRatio')}
              imageRatio={form.watch('ImageRatio')}
              audioRatio={form.watch('AudioRatio')}
              audioCompletionRatio={form.watch('AudioCompletionRatio')}
              billingMode={form.watch('BillingMode')}
              billingExpr={form.watch('BillingExpr')}
              candidateModelNames={
                isUnsetVariant ? enabledModelsQuery.data?.data : undefined
              }
              candidateModelsLoading={
                isUnsetVariant && enabledModelsQuery.isLoading
              }
              filterMode={isUnsetVariant ? 'unset' : 'all'}
              onSave={handleSave}
              isSaving={isSaving}
              onChange={(field, value) => {
                const fieldMap: Record<string, keyof ModelFormValues> = {
                  'billing_setting.billing_mode': 'BillingMode',
                  'billing_setting.billing_expr': 'BillingExpr',
                }
                const formField =
                  fieldMap[field] || (field as keyof ModelFormValues)
                handleFieldChange(formField, value)
              }}
            />

            {!isUnsetVariant && (
              <FormField
                control={form.control}
                name='ExposeRatioEnabled'
                render={({ field }) => (
                  <SettingsSwitchItem>
                    <SettingsSwitchContent>
                      <FormLabel>{t('Expose ratio API')}</FormLabel>
                      <FormDescription>
                        {t(
                          'Allow clients to query configured ratios via `/api/ratio`.'
                        )}
                      </FormDescription>
                    </SettingsSwitchContent>
                    <FormControl>
                      <Switch
                        checked={field.value}
                        onCheckedChange={field.onChange}
                      />
                    </FormControl>
                  </SettingsSwitchItem>
                )}
              />
            )}
          </div>
        ) : (
          <SettingsForm onSubmit={form.handleSubmit(onSave)}>
            <div className='grid min-w-0 gap-x-5 gap-y-8 lg:grid-cols-2 2xl:grid-cols-3'>
              {modelJsonFields.map((config) => (
                <ModelJsonTextareaField
                  key={config.name}
                  form={form}
                  name={config.name}
                  label={t(config.labelKey)}
                  description={t(config.descriptionKey)}
                />
              ))}
            </div>

            <FormField
              control={form.control}
              name='ExposeRatioEnabled'
              render={({ field }) => (
                <SettingsSwitchItem>
                  <SettingsSwitchContent>
                    <FormLabel>{t('Expose ratio API')}</FormLabel>
                    <FormDescription>
                      {t(
                        'Allow clients to query configured ratios via `/api/ratio`.'
                      )}
                    </FormDescription>
                  </SettingsSwitchContent>
                  <FormControl>
                    <Switch
                      checked={field.value}
                      onCheckedChange={field.onChange}
                    />
                  </FormControl>
                </SettingsSwitchItem>
              )}
            />
          </SettingsForm>
        )}
      </Form>
    </div>
  )
})
