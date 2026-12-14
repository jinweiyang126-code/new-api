import { createFileRoute, redirect } from '@tanstack/react-router'

export const Route = createFileRoute('/console-preview')({
  beforeLoad: () => {
    throw redirect({
      to: '/dashboard/$section',
      params: { section: 'overview' },
      replace: true,
    })
  },
})
