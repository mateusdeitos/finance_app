import { useQuery, useQueryClient } from '@tanstack/react-query'
import { fetchInvestmentAssets } from '@/api/investments'
import { Investments } from '@/types/investments'
import { QueryKeys } from '@/utils/queryKeys'

/** All of the user's investment assets (with summaries); slice per account via `select`. */
export function useInvestmentAssets<T = Investments.Asset[]>(select?: (data: Investments.Asset[]) => T) {
  const queryClient = useQueryClient()
  const query = useQuery({
    queryKey: [QueryKeys.InvestmentAssets],
    queryFn: () => fetchInvestmentAssets(),
    select,
  })
  const invalidate = () => queryClient.invalidateQueries({ queryKey: [QueryKeys.InvestmentAssets] })
  return { query, invalidate }
}
