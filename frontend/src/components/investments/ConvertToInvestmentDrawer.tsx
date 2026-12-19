import { useForm, FormProvider } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { Alert, Button, Group, Stack, Text } from '@mantine/core'
import { ResponsiveDrawer } from '@/components/ResponsiveDrawer'
import { useDrawerContext } from '@/utils/renderDrawer'
import { useInvalidateInvestmentData } from '@/hooks/useInvalidateInvestmentData'
import { useConvertToInvestmentAccount } from '@/hooks/useConvertToInvestmentAccount'
import { AssetListFields } from './AssetListFields'
import { ConvertBalanceComparison } from './ConvertBalanceComparison'
import { convertSchema, emptyAsset, toAssetInput, type ConvertFormValues } from './assetSchema'
import { Transactions } from '@/types/transactions'
import { InvestmentsTestIds } from '@/testIds'

interface Props {
  account: Transactions.Account
}

/** Migrates an existing account to the investment type, asking for its assets. */
export function ConvertToInvestmentDrawer({ account }: Props) {
  const { opened, close, reject } = useDrawerContext<Transactions.Account>()
  const invalidateInvestmentData = useInvalidateInvestmentData()
  const { mutation } = useConvertToInvestmentAccount()

  const form = useForm<ConvertFormValues>({
    resolver: zodResolver(convertSchema),
    defaultValues: { assets: [emptyAsset()], adjust_balance: false },
  })

  const submit = form.handleSubmit((values) =>
    mutation.mutate(
      { accountId: account.id, assets: values.assets.map(toAssetInput), adjust_balance: values.adjust_balance },
      {
        onSuccess: async (converted) => {
          await invalidateInvestmentData()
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
              Informe os ativos que estão nesta conta. As transações existentes não mudam: os ativos
              indicam como o saldo está aplicado. Se a soma dos ativos for diferente do saldo, você pode
              lançar a diferença como valorização ou desvalorização.
            </Text>
            <AssetListFields />
            <ConvertBalanceComparison accountId={account.id} />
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
