import { Button, Card, Group, SimpleGrid, Stack, Text } from '@mantine/core'
import { IconPlus } from '@tabler/icons-react'
import { AccountAvatar } from '@/components/AccountAvatar'
import { useBalance } from '@/hooks/useBalance'
import { useInvestmentAssets } from '@/hooks/useInvestmentAssets'
import { Transactions } from '@/types/transactions'
import { Investments } from '@/types/investments'
import { formatBalance } from '@/utils/formatCents'
import { AssetCard, type AssetAction } from './AssetCard'
import { InvestmentsTestIds } from '@/testIds'

interface Props {
  account: Transactions.Account
  onNewAsset: (account: Transactions.Account) => void
  onAssetAction: (asset: Investments.Asset, action: AssetAction) => void
}

function positionOf(asset: Investments.Asset): number {
  return asset.summary?.current_balance ?? asset.initial_balance
}

/**
 * One investment account: its balance split into invested position (sum of
 * the assets) and uninvested cash (dividends, untracked transfers…), plus the
 * asset cards.
 */
export function InvestmentAccountSection({ account, onNewAsset, onAssetAction }: Props) {
  const now = new Date()
  const { query: assetsQuery } = useInvestmentAssets((assets) => assets.filter((a) => a.account_id === account.id))
  const { query: balanceQuery } = useBalance(
    { month: now.getMonth() + 1, year: now.getFullYear(), accumulated: true, accountIds: [account.id], hideSettlements: true },
    (r) => r.balance,
  )

  const assets = assetsQuery.data ?? []
  const invested = assets.reduce((sum, a) => sum + positionOf(a), 0)
  const balance = balanceQuery.data
  const cash = balance != null ? balance - invested : undefined

  return (
    <Stack gap="sm" data-testid={InvestmentsTestIds.AccountSection(account.id)}>
      <Card withBorder radius="md" p="md">
        <Stack gap="sm">
          <Group justify="space-between" wrap="nowrap">
            <Group gap="sm" wrap="nowrap" style={{ minWidth: 0 }}>
              <AccountAvatar account={account} size="md" />
              <Text fw={700} truncate>{account.name}</Text>
            </Group>
            <Button
              size="xs"
              variant="light"
              leftSection={<IconPlus size={14} />}
              onClick={() => onNewAsset(account)}
              data-testid={InvestmentsTestIds.BtnNewAsset(account.id)}
            >
              Ativo
            </Button>
          </Group>
          <SimpleGrid cols={3} spacing="xs">
            <Stack gap={0}>
              <Text size="xs" c="dimmed">Saldo da conta</Text>
              <Text fw={700} data-testid={InvestmentsTestIds.AccountTotal(account.id)}>
                {balance != null ? formatBalance(balance) : '—'}
              </Text>
            </Stack>
            <Stack gap={0}>
              <Text size="xs" c="dimmed">Em ativos</Text>
              <Text fw={600}>{formatBalance(invested)}</Text>
            </Stack>
            <Stack gap={0}>
              <Text size="xs" c="dimmed">Em caixa</Text>
              <Text fw={600} c={cash != null && cash < 0 ? 'red' : undefined} data-testid={InvestmentsTestIds.AccountCash(account.id)}>
                {cash != null ? formatBalance(cash) : '—'}
              </Text>
            </Stack>
          </SimpleGrid>
        </Stack>
      </Card>

      {assets.length === 0 && !assetsQuery.isLoading ? (
        <Text size="sm" c="dimmed" ta="center">Nenhum ativo cadastrado nesta conta</Text>
      ) : (
        assets.map((asset) => <AssetCard key={asset.id} asset={asset} onAction={onAssetAction} />)
      )}
    </Stack>
  )
}
