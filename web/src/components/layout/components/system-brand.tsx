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
import { Link } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { useTheme } from '@/context/theme-provider'
import { LANDING_LOGO_MARK_SRC } from '@/features/home/lib/landing-brand'
import { LandingHeaderLogo } from '@/features/home/lib/landing-header-logo'
import { useStatus } from '@/hooks/use-status'

type SystemBrandProps = {
  defaultName?: string
  defaultVersion?: string
  variant?: 'sidebar' | 'inline'
}

export function SystemBrand(props: SystemBrandProps) {
  const { t } = useTranslation()
  const { status } = useStatus()
  const { resolvedTheme } = useTheme()
  const version =
    status?.version || props.defaultVersion || t('Unknown version')

  return (
    <Link
      to='/'
      aria-label={t('Go to home')}
      className='flex min-w-0 flex-col gap-1 px-2 py-2'
    >
      <span className='group-data-[collapsible=icon]:hidden'>
        <LandingHeaderLogo
          className={
            props.variant === 'inline'
              ? 'h-[20.23px] w-auto max-w-full object-contain object-left'
              : 'h-7 w-auto max-w-full object-contain object-left'
          }
        />
      </span>
      <img
        src={
          resolvedTheme === 'light'
            ? '/landing/alphast-mark-light.svg'
            : LANDING_LOGO_MARK_SRC
        }
        alt='Alphast'
        className='hidden size-8 object-contain group-data-[collapsible=icon]:block'
      />
      {props.variant !== 'inline' && (
        <span className='text-muted-foreground text-xs group-data-[collapsible=icon]:hidden'>
          {version}
        </span>
      )}
    </Link>
  )
}
