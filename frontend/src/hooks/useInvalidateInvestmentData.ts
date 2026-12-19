import { useQueryClient } from '@tanstack/react-query'
import { QueryKeys } from '@/utils/queryKeys'

/**
 * Returns a callback that refreshes everything an investment movement touches:
 * asset summaries, movement history, account balances and transaction lists.
 * Movements create regular transactions, so balance/transactions queries for
 * any period may be stale — invalidate them by key prefix instead of
 * subscribing to a specific period.
 */
export function useInvalidateInvestmentData() {
  const queryClient = useQueryClient()
  return () =>
    Promise.all(
      [
        QueryKeys.InvestmentAssets,
        QueryKeys.InvestmentMovements,
        QueryKeys.InvestmentLinkableTransfers,
        QueryKeys.Balance,
        QueryKeys.Transactions,
        QueryKeys.Accounts,
      ].map((key) => queryClient.invalidateQueries({ queryKey: [key] })),
    )
}
