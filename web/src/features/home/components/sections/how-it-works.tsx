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
import { KeyRound, Terminal, UserPlus } from 'lucide-react'
import { useTranslation } from 'react-i18next'

import { AnimateInView } from '@/components/animate-in-view'

export function HowItWorks() {
  const { t } = useTranslation()

  const steps = [
    {
      num: '1',
      title: t('Create an account'),
      desc: t('Register, then use the console or accept a customer invite.'),
      icon: <UserPlus className='size-6' strokeWidth={1.5} />,
    },
    {
      num: '2',
      title: t('Issue a token'),
      desc: t(
        'Create a personal key or a workspace token with the right quota.'
      ),
      icon: <KeyRound className='size-6' strokeWidth={1.5} />,
    },
    {
      num: '3',
      title: t('Call the API'),
      desc: t(
        'Send requests to OpenAI-compatible /v1 for chat, image, and video.'
      ),
      icon: <Terminal className='size-6' strokeWidth={1.5} />,
    },
  ]

  return (
    <section className='relative z-10 px-6 py-20 md:py-28 lg:py-32'>
      <div className='mx-auto max-w-[1200px]'>
        <AnimateInView className='mb-16 flex flex-col items-center text-center md:mb-20'>
          <p className='text-muted-foreground mb-4 text-sm font-medium tracking-[0.18em] uppercase'>
            {t('How It Works')}
          </p>
          <h2 className='text-[clamp(1.85rem,3.6vw,2.85rem)] font-semibold tracking-tight'>
            {t('Three steps to start calling')}
          </h2>
        </AnimateInView>

        <div className='grid gap-10 md:grid-cols-3 md:gap-12'>
          {steps.map((step, i) => (
            <AnimateInView
              key={step.num}
              delay={i * 150}
              animation='fade-up'
              className='relative flex flex-col items-center text-center'
            >
              <div className='relative mb-6'>
                <div className='text-muted-foreground border-border bg-card flex size-16 items-center justify-center rounded-[12px] border transition-colors'>
                  {step.icon}
                </div>
                <div className='bg-primary text-primary-foreground absolute -top-2 -right-2 flex size-6 items-center justify-center rounded-full text-xs font-bold'>
                  {step.num}
                </div>
              </div>
              <h3 className='mb-2 text-lg font-semibold tracking-tight'>
                {step.title}
              </h3>
              <p className='text-muted-foreground max-w-[280px] text-sm leading-relaxed'>
                {step.desc}
              </p>
            </AnimateInView>
          ))}
        </div>
      </div>
    </section>
  )
}
