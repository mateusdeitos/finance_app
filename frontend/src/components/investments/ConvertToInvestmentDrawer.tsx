import { useForm, FormProvider } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { Alert, Button, Group, Stack, Text } from '@mantine/core'
import { ResponsiveDrawer } from '@/components/ResponsiveDrawer'
import { useDrawerContext } from '@/utils/renderDrawer'
import { useAccounts } from '@/hooks/useAccounts'
import { useInvestmentAssets } from '@/hooks/useInvestmentAssets'
import { useConvertToInvestmentAccount } from '@/hooks/useConvertToInvestmentAccount'
import { AssetListFields } from './AssetListFields'
import { assetListSchema, emptyAsset, toAssetInput } from './assetSchema'
import { Transactions } from '@/types/transactions'
import { InvestmentsTestIds } from '@/testIds'
import type { z } from 'zod'

type FormValues = z.infer<typeof assetListSchema>

interface Props {
  account: Transactions.Account
}

/** Migrates an existing account to the investment type, asking for its assets. */
export function ConvertToInvestmentDrawer({ account }: Props) {
  const { opened, close, reject } = useDrawerContext<Transactions.Account>()
  const { invalidate: invalidateAccounts } = useAccounts()
  const { invalidate: invalidateAssets } = useInvestmentAssets()
  const { mutation } = useConvertToInvestmentAccount()

  const form = useForm<FormValues>({
    resolver: zodResolver(assetListSchema),
    defaultValues: { assets: [emptyAsset()] },
  })

  const submit = form.handleSubmit((values) =>
    mutation.mutate(
      { accountId: account.id, assets: values.assets.map(toAssetInput) },
      {
        onSuccess: async (converted) => {
          await Promise.all([invalidateAccounts(), invalidateAssets()])
          close(converted)
        },
      },
    ),
  )

  return (
    <ResponsiveDrawer
      opened={opened}
      onClose={reject}
      title={`Converter "${account.name}" em investimento`}
      data-testid={InvestmentsTestIds.ConvertDrawer}
    >
      <FormProvider {...form}>
        <form onSubmit={submit} noValidate>
          <Stack gap="md">
            {mutation.error && (
              <Alert color="red" title="Erro" variant="light" data-testid={InvestmentsTestIds.AlertFormError}>
                {mutation.error.message}
              </Alert>
            )}
            <Text size="sm" c="dimmed">
              Informe os ativos que estão nesta conta. O saldo da conta e as transações existentes não
              mudam: os ativos indicam como esse saldo está aplicado.
            </Text>
            <AssetListFields />
            <Group justify="flex-end">
              <Button type="submit" loading={mutation.isPending} data-testid={InvestmentsTestIds.BtnConfirmConvert}>
                Converter
              </Button>
            </Group>
          </Stack>
        </form>
      </FormProvider>
    </ResponsiveDrawer>
  )
}
