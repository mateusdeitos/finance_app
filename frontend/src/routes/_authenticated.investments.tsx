import { createFileRoute } from '@tanstack/react-router'
import { InvestmentsPage } from '@/pages/InvestmentsPage'

export const Route = createFileRoute('/_authenticated/investments')({
  component: InvestmentsPage,
})
