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
import { ArrowRight } from 'lucide-react'
import { useTranslation } from 'react-i18next'

import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'

import { getDefaultStats } from '../../constants'
import { StatCounter } from '../stat-counter'

interface HeroProps {
  className?: string
  isAuthenticated?: boolean
}

export function Hero(props: HeroProps) {
  const { t } = useTranslation()
  const stats = getDefaultStats(t)
  const primaryTo = props.isAuthenticated ? '/dashboard' : '/sign-up'
  const primaryLabel = props.isAuthenticated
    ? t('Go to Dashboard')
    : t('Get Started')

  return (
    <section
      className={cn(
        'relative z-10 flex min-h-svh flex-col items-center justify-start overflow-hidden px-6 pt-20 md:justify-center md:pt-0',
        props.className
      )}
    >
      <div
        aria-hidden
        className='landing-glow pointer-events-none absolute inset-0 -z-10'
      />

      <div className='relative top-[72px] mx-auto flex w-full max-w-[1200px] flex-col items-center text-center'>
        <p
          className='landing-animate-fade-up relative -top-[24px] text-muted-foreground mb-5 text-base font-normal leading-[26px] opacity-0'
          style={{ animationDelay: '0ms' }}
        >
          {t('Connect. Route. Scale. Instantly.')}
        </p>

        <h1
          className='landing-animate-fade-up relative -top-[12px] w-full max-w-full text-[clamp(1.5rem,(100vw-4rem)/17.5,76px)] leading-[1.08] font-semibold tracking-tight capitalize opacity-0'
          style={{ animationDelay: '70ms' }}
        >
          <span className='text-foreground block sm:whitespace-nowrap'>
            {t('One Gateway to Global AI')}
          </span>
          <span className='landing-hero-gradient mt-[16px] inline-block max-w-full px-[0.08em] sm:whitespace-nowrap'>
            {t('Better Models & Better Prices')}
          </span>
        </h1>

        <p
          className='landing-animate-fade-up relative -top-[16px] text-muted-foreground mt-[60px] max-w-3xl text-[14px] font-normal leading-relaxed tracking-[-0.01em] opacity-0 md:text-[22px] md:leading-8 xl:whitespace-nowrap'
          style={{ animationDelay: '140ms' }}
        >
          {t(
            'Call chat, image, and video through a single OpenAI-compatible API.'
          )}
        </p>

        <div
          className='landing-animate-fade-up mt-[88px] flex w-full max-w-[240px] flex-col items-stretch justify-center gap-5 opacity-0 md:w-auto md:max-w-none md:flex-row md:flex-nowrap md:items-center md:gap-5'
          style={{ animationDelay: '200ms' }}
        >
          <Button
            className='group bg-primary text-primary-foreground hover:bg-primary/90 h-12 w-full shrink-0 rounded-full px-[40px] text-base font-normal md:h-14 md:w-auto md:text-lg'
            render={<Link to={primaryTo} />}
          >
            {primaryLabel}
            <ArrowRight className='ml-1 size-[22px] transition-transform duration-200 group-hover:translate-x-0.5' />
          </Button>
          {!props.isAuthenticated && (
            <Button
              variant='outline'
              className='pricing-button text-foreground hover:bg-muted/40 h-12 w-full shrink-0 rounded-full border-[#CDCDCD] px-[40px] text-base font-normal md:h-14 md:w-auto md:text-lg'
              render={<Link to='/pricing' />}
            >
              {t('View Pricing')}
            </Button>
          )}
        </div>

        <div
          className='landing-animate-fade-up relative top-[20px] mt-[132px] grid w-full max-w-4xl grid-cols-2 gap-8 opacity-0 md:max-w-[1016px] md:grid-cols-4 md:gap-x-[80px] md:gap-y-10'
          style={{ animationDelay: '280ms' }}
        >
          {stats.map((stat) => (
            <div key={stat.description} className='text-center'>
              <p className='text-foreground text-[clamp(1.75rem,4vw,2.875rem)] leading-tight font-semibold tracking-[-0.02em]'>
                <StatCounter end={stat.end} suffix={stat.suffix} />
              </p>
              <p className='text-muted-foreground mt-1 text-xs leading-[22px] md:text-sm md:whitespace-nowrap'>
                {stat.description}
              </p>
            </div>
          ))}
        </div>
      </div>
    </section>
  )
}
