import { Controller, useFormContext, useWatch } from 'react-hook-form'
import { Card, Group, SimpleGrid, Stack, Switch, Text } from '@mantine/core'
import { useAccountCurrentBalance } from '@/hooks/useAccountCurrentBalance'
import { formatBalance } from '@/utils/formatCents'
import { InvestmentsTestIds } from '@/testIds'
import type { ConvertFormValues } from './assetSchema'

interface Props {
  accountId: number
}

/**
 * Compares the account's current balance with the sum of the informed assets
 * and lets the user register the difference as appreciation (assets above the
 * balance) or depreciation (assets below it) when converting the account.
 */
export function ConvertBalanceComparison({ accountId }: Props) {
  const { control } = useFormContext<ConvertFormValues>()
  const assets = useWatch({ control, name: 'assets' })
  const { query: balanceQuery } = useAccountCurrentBalance(accountId)

  const assetsTotal = (assets ?? []).reduce((sum, a) => sum + (Number(a?.current_balance) || 0), 0)
  const balance = balanceQuery.data
  const difference = balance != null ? assetsTotal - balance : undefined
  const kindLabel = difference != null && difference > 0 ? 'valorização' : 'desvalorização'
  const absDifference = difference != null ? Math.abs(difference) : 0

  return (
    <Card withBorder radius="md" p="sm">
      <Stack gap="sm">
        <SimpleGrid cols={3} spacing="xs">
          <Stack gap={0}>
            <Text size="xs" c="dimmed">Saldo da conta</Text>
            <Text fw={600} size="sm" data-testid={InvestmentsTestIds.ConvertAccountBalance}>
              {balance != null ? formatBalance(balance) : '—'}
            </Text>
          </Stack>
          <Stack gap={0}>
            <Text size="xs" c="dimmed">Soma dos ativos</Text>
            <Text fw={600} size="sm" data-testid={InvestmentsTestIds.ConvertAssetsTotal}>
              {formatBalance(assetsTotal)}
            </Text>
          </Stack>
          <Stack gap={0}>
            <Text size="xs" c="dimmed">Diferença</Text>
            <Text
              fw={600}
              size="sm"
              c={difference ? (difference > 0 ? 'teal' : 'red') : undefined}
              data-testid={InvestmentsTestIds.ConvertDifference}
            >
              {difference != null ? formatBalance(difference) : '—'}
            </Text>
          </Stack>
        </SimpleGrid>

        {difference === 0 && (
          <Text size="xs" c="dimmed">A soma dos ativos bate com o saldo da conta.</Text>
        )}

        {difference != null && difference !== 0 && (
          <Group>
            <Controller
              control={control}
              name="adjust_balance"
              render={({ field }) => (
                <Switch
                  checked={field.value}
                  onChange={(e) => field.onChange(e.currentTarget.checked)}
                  label={`Lançar ${formatBalance(absDifference)} como ${kindLabel}`}
                  description={
                    field.value
                      ? adjustDescription(difference, (assets ?? []).length)
                      : keepDescription(difference)
                  }
                  data-testid={InvestmentsTestIds.SwitchAdjustBalance}
                />
              )}
            />
          </Group>
        )}
      </Stack>
    </Card>
  )
}

function adjustDescription(difference: number, assetCount: number): string {
  const base =
    difference > 0
      ? 'Uma receita de valorização é lançada hoje e o saldo da conta passa a ser a soma dos ativos.'
      : 'Uma despesa de desvalorização é lançada hoje e o saldo da conta passa a ser a soma dos ativos.'
  return assetCount > 1 ? `${base} O valor é dividido entre os ativos proporcionalmente ao saldo de cada um.` : base
}

function keepDescription(difference: number): string {
  return difference > 0
    ? `Sem o ajuste, o saldo da conta não muda e a conta mostrará ${formatBalance(-difference)} em caixa.`
    : `Sem o ajuste, o saldo da conta não muda e ${formatBalance(-difference)} ficam como dinheiro em caixa.`
}
