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
import { zodResolver } from '@hookform/resolvers/zod'
import { useEffect, useRef } from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import * as z from 'zod'

import { JsonCodeEditor } from '@/components/json-code-editor'
import {
  Form,
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'

import { SettingsForm } from '../components/settings-form-layout'
import { SettingsPageFormActions } from '../components/settings-page-context'
import { SettingsSection } from '../components/settings-section'
import { useUpdateOption } from '../hooks/use-update-option'
import {
  formatJsonForTextarea,
  normalizeJsonString,
  validateJsonString,
} from './utils'

const KEYWORD_FIELDS = [
  'unclassified_model_keywords',
  'chat_model_keywords',
  'image_model_keywords',
  'video_model_keywords',
] as const

type KeywordField = (typeof KEYWORD_FIELDS)[number]

const keywordListSchema = z.string().superRefine((value, ctx) => {
  const result = validateJsonString(value, {
    allowEmpty: true,
    predicate: (parsed) =>
      Array.isArray(parsed) && parsed.every((item) => typeof item === 'string'),
    predicateMessage: 'Expected a JSON array of model keywords',
  })
  if (!result.valid) {
    ctx.addIssue({
      code: z.ZodIssueCode.custom,
      message: result.message || 'Invalid JSON array',
    })
  }
})

const schema = z.object({
  miorouter: z.object({
    unclassified_model_keywords: keywordListSchema,
    chat_model_keywords: keywordListSchema,
    image_model_keywords: keywordListSchema,
    video_model_keywords: keywordListSchema,
  }),
})

type MioRouterSettingsFormValues = z.output<typeof schema>
type MioRouterSettingsFormInput = z.input<typeof schema>

type FlatMioRouterSettings = Record<`miorouter.${KeywordField}`, string>

const FIELD_COPY: Record<
  KeywordField,
  { label: string; description: string; placeholder: string[] }
> = {
  unclassified_model_keywords: {
    label: 'Keep-default model keywords',
    description:
      'Models matching these keywords skip classification and keep the MioRouter default endpoints (video and chat). Checked first.',
    placeholder: ['pro_prompt'],
  },
  chat_model_keywords: {
    label: 'Chat model keywords',
    description:
      'Models matching these keywords only expose the chat endpoint and appear in Chat experience.',
    placeholder: ['papaya'],
  },
  image_model_keywords: {
    label: 'Image model keywords',
    description:
      'Models matching these keywords only expose the image generation endpoint and appear in Image experience.',
    placeholder: ['_image'],
  },
  video_model_keywords: {
    label: 'Video model keywords',
    description:
      'Models matching these keywords only expose the video endpoint and appear in Video experience.',
    placeholder: ['berry'],
  },
}

function toFlat(
  values: MioRouterSettingsFormInput['miorouter']
): FlatMioRouterSettings {
  return {
    'miorouter.unclassified_model_keywords': normalizeJsonString(
      values.unclassified_model_keywords
    ),
    'miorouter.chat_model_keywords': normalizeJsonString(
      values.chat_model_keywords
    ),
    'miorouter.image_model_keywords': normalizeJsonString(
      values.image_model_keywords
    ),
    'miorouter.video_model_keywords': normalizeJsonString(
      values.video_model_keywords
    ),
  }
}

function buildFormDefaults(
  values: MioRouterSettingsFormInput
): MioRouterSettingsFormInput {
  return {
    miorouter: {
      unclassified_model_keywords: formatJsonForTextarea(
        values.miorouter.unclassified_model_keywords
      ),
      chat_model_keywords: formatJsonForTextarea(
        values.miorouter.chat_model_keywords
      ),
      image_model_keywords: formatJsonForTextarea(
        values.miorouter.image_model_keywords
      ),
      video_model_keywords: formatJsonForTextarea(
        values.miorouter.video_model_keywords
      ),
    },
  }
}

type MioRouterSettingsCardProps = {
  defaultValues: MioRouterSettingsFormInput
}

export function MioRouterSettingsCard({
  defaultValues,
}: MioRouterSettingsCardProps) {
  const { t } = useTranslation()
  const updateOption = useUpdateOption()
  const baselineRef = useRef<FlatMioRouterSettings>(
    toFlat(defaultValues.miorouter)
  )

  const form = useForm<
    MioRouterSettingsFormInput,
    unknown,
    MioRouterSettingsFormValues
  >({
    resolver: zodResolver(schema),
    defaultValues: buildFormDefaults(defaultValues),
  })

  useEffect(() => {
    baselineRef.current = toFlat(defaultValues.miorouter)
    form.reset(buildFormDefaults(defaultValues))
  }, [defaultValues, form])

  const onSubmit = async (values: MioRouterSettingsFormValues) => {
    const normalized = toFlat(values.miorouter)
    const updates = (
      Object.keys(normalized) as Array<keyof FlatMioRouterSettings>
    ).filter((key) => normalized[key] !== baselineRef.current[key])

    if (updates.length === 0) {
      toast.info(t('No changes to save'))
      return
    }

    for (const key of updates) {
      await updateOption.mutateAsync({
        key,
        value: normalized[key] || '[]',
      })
    }
    baselineRef.current = normalized
  }

  return (
    <SettingsSection title={t('MioRouter')}>
      <Form {...form}>
        <SettingsForm onSubmit={form.handleSubmit(onSubmit)}>
          <SettingsPageFormActions
            onSave={form.handleSubmit(onSubmit)}
            isSaving={updateOption.isPending}
          />
          <p className='text-muted-foreground text-sm'>
            {t(
              'Classify MioRouter models by case-insensitive substring match on the model name. Lists are checked in order: keep-default, chat, image, video; the first match wins. Unmatched models keep the default endpoints (video and chat). Changes reach Model Square and the experience center within about a minute.'
            )}
          </p>
          {KEYWORD_FIELDS.map((key) => (
            <FormField
              key={key}
              control={form.control}
              name={`miorouter.${key}`}
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{t(FIELD_COPY[key].label)}</FormLabel>
                  <FormControl>
                    <JsonCodeEditor
                      value={field.value}
                      onChange={field.onChange}
                      name={field.name}
                      onBlur={field.onBlur}
                      textareaRef={field.ref}
                      placeholder={JSON.stringify(
                        FIELD_COPY[key].placeholder,
                        null,
                        2
                      )}
                      heightClassName='h-40 min-h-40 max-h-40'
                      aria-invalid={Boolean(
                        form.formState.errors.miorouter?.[key]
                      )}
                    />
                  </FormControl>
                  <FormDescription>
                    {t(FIELD_COPY[key].description)}
                  </FormDescription>
                  <FormMessage />
                </FormItem>
              )}
            />
          ))}
        </SettingsForm>
      </Form>
    </SettingsSection>
  )
}
