import { useState } from 'react'
import { SegmentedControl, Stack } from '@mantine/core'
import { ResponsiveDrawer } from '@/components/ResponsiveDrawer'
import { useDrawerContext } from '@/utils/renderDrawer'
import { useAccounts } from '@/hooks/useAccounts'
import { useCreateAccount } from '@/hooks/useCreateAccount'
import { useUpdateAccount } from '@/hooks/useUpdateAccount'
import { useCreateInvestmentAccount } from '@/hooks/useCreateInvestmentAccount'
import { useInvestmentAssets } from '@/hooks/useInvestmentAssets'
import { Transactions } from '@/types/transactions'
import { Investments } from '@/types/investments'
import { AccountForm, AccountFormValues } from './AccountForm'
import { InvestmentAccountForm } from '@/components/investments/InvestmentAccountForm'
import { DEFAULT_AVATAR_COLOR } from './ColorSwatchPicker'
import { AccountsTestIds, InvestmentsTestIds } from '@/testIds'

interface Props {
  account?: Transactions.Account
}

export function AccountDrawer({ account }: Props) {
  const { opened, close, reject } = useDrawerContext<Transactions.Account | void>()
  const { invalidate } = useAccounts()
  const { invalidate: invalidateAssets } = useInvestmentAssets()
  const [accountType, setAccountType] = useState<Investments.AccountType>('checking')

  const { mutation: createMutation } = useCreateAccount()
  const { mutation: createInvestmentMutation } = useCreateInvestmentAccount()
  const { mutation: updateMutation } = useUpdateAccount({
    onSuccess: async () => { await invalidate(); close() },
  })

  const isPending = createMutation.isPending || updateMutation.isPending
  const error = (createMutation.error ?? updateMutation.error)?.message

  function handleSubmit(values: AccountFormValues) {
    const payload = {
      name: values.name,
      description: values.description || undefined,
      initial_balance: values.initial_balance,
      avatar_background_color: values.avatar_background_color,
    }
    if (account) {
      updateMutation.mutate({ id: account.id, payload })
    } else {
      createMutation.mutate(payload, {
        onSuccess: async (created) => { await invalidate(); close(created) },
      })
    }
  }

  function handleSubmitInvestment(payload: Investments.CreateAccountPayload) {
    createInvestmentMutation.mutate(payload, {
      onSuccess: async (created) => {
        await Promise.all([invalidate(), invalidateAssets()])
        close(created)
      },
    })
  }

  const initialValues = account
    ? { name: account.name, description: account.description ?? '', initial_balance: account.initial_balance, avatar_background_color: account.avatar_background_color ?? DEFAULT_AVATAR_COLOR }
    : undefined

  return (
    <ResponsiveDrawer
      opened={opened}
      onClose={reject}
      title={account ? 'Editar Conta' : 'Nova Conta'}
      data-testid={AccountsTestIds.Drawer}
    >
      <Stack gap="md">
        {!account && (
          <SegmentedControl
            fullWidth
            value={accountType}
            onChange={(v) => setAccountType(v as Investments.AccountType)}
            data-testid={InvestmentsTestIds.SegmentAccountType}
            data={[
              {
                value: 'checking',
                label: <span data-testid={InvestmentsTestIds.SegmentAccountTypeOption('checking')}>Conta corrente</span>,
              },
              {
                value: 'investment',
                label: <span data-testid={InvestmentsTestIds.SegmentAccountTypeOption('investment')}>Investimento</span>,
              },
            ]}
          />
        )}

        {!account && accountType === 'investment' ? (
          <InvestmentAccountForm
            onSubmit={handleSubmitInvestment}
            isPending={createInvestmentMutation.isPending}
            error={createInvestmentMutation.error?.message}
          />
        ) : (
          <AccountForm
            initialValues={initialValues}
            onSubmit={handleSubmit}
            isPending={isPending}
            error={error}
          />
        )}
      </Stack>
    </ResponsiveDrawer>
  )
}
