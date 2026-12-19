import { useBalance } from '@/hooks/useBalance'

/**
 * Current balance of one account as the app shows it: accumulated up to the
 * current month, settlements excluded. Mirrors the balance the backend uses
 * when adjusting an account converted to investment.
 */
export function useAccountCurrentBalance(accountId: number) {
  const now = new Date()
  return useBalance(
    { month: now.getMonth() + 1, year: now.getFullYear(), accumulated: true, accountIds: [accountId], hideSettlements: true },
    (r) => r.balance,
  )
}
