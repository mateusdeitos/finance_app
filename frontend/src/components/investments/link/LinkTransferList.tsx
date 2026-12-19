import { Controller, useFormContext } from 'react-hook-form'
import { Badge, Checkbox, Group, Paper, Stack, Text } from '@mantine/core'
import { useAccounts } from '@/hooks/useAccounts'
import { Investments } from '@/types/investments'
import { formatBalance } from '@/utils/formatCents'
import { parseDate } from '@/utils/parseDate'
import { signedTransferAmount } from '@/utils/investments'
import { InvestmentsTestIds } from '@/testIds'
import type { LinkTransfersFormValues } from './linkTransfersSchema'

const dateFormatter = new Intl.DateTimeFormat('pt-BR')

interface Props {
  transfers: Investments.LinkableTransfer[]
}

/** Checkbox list of the transfers that can be linked to the asset. */
export function LinkTransferList({ transfers }: Props) {
  const { control } = useFormContext<LinkTransfersFormValues>()
  const { query: accountNames } = useAccounts((accounts) => new Map(accounts.map((a) => [a.id, a.name])))

  return (
    <Controller
      control={control}
      name="transaction_ids"
      render={({ field, fieldState }) => {
        const selected = new Set(field.value)
        const toggle = (id: number, checked: boolean) =>
          field.onChange(checked ? [...field.value, id] : field.value.filter((v) => v !== id))
        return (
          <Stack gap="xs">
            {transfers.map((t) => {
              const counterpart = t.counterpart_account_id != null
                ? accountNames.data?.get(t.counterpart_account_id)
                : undefined
              const isContribution = t.kind === 'contribution'
              return (
                <Paper key={t.transaction_id} withBorder radius="md" p="sm">
                  <Group justify="space-between" wrap="nowrap" align="flex-start">
                    <Group gap="sm" wrap="nowrap" align="flex-start" style={{ minWidth: 0 }}>
                      <Checkbox
                        mt={2}
                        checked={selected.has(t.transaction_id)}
                        onChange={(e) => toggle(t.transaction_id, e.currentTarget.checked)}
                        aria-label={`Vincular ${t.description}`}
                        data-testid={InvestmentsTestIds.CheckboxLinkTransfer(t.transaction_id)}
                      />
                      <Stack gap={2} style={{ minWidth: 0 }}>
                        <Group gap="xs">
                          <Badge size="xs" variant="light" color={isContribution ? 'blue' : 'orange'}>
                            {isContribution ? 'Aporte' : 'Resgate'}
                          </Badge>
                          <Text size="xs" c="dimmed">{dateFormatter.format(parseDate(t.date))}</Text>
                          {t.before_registration && (
                            <Badge size="xs" variant="outline" color="gray">Antes do cadastro</Badge>
                          )}
                        </Group>
                        <Text size="sm" truncate>{t.description}</Text>
                        {counterpart && (
                          <Text size="xs" c="dimmed">{isContribution ? `De: ${counterpart}` : `Para: ${counterpart}`}</Text>
                        )}
                      </Stack>
                    </Group>
                    <Text size="sm" fw={600} c={isContribution ? 'teal' : 'red'} style={{ whiteSpace: 'nowrap' }}>
                      {formatBalance(signedTransferAmount(t))}
                    </Text>
                  </Group>
                </Paper>
              )
            })}
            {fieldState.error && <Text size="xs" c="red">{fieldState.error.message}</Text>}
          </Stack>
        )
      }}
    />
  )
}
