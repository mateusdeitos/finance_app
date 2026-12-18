import { Autocomplete, Group, NumberInput, Select, Stack, TextInput } from '@mantine/core'
import { Controller, useFormContext, type FieldPath, type FieldValues } from 'react-hook-form'
import { CurrencyInput } from '@/components/transactions/form/CurrencyInput'
import { ASSET_TYPE_OPTIONS, BROKER_SUGGESTIONS } from '@/utils/investments'
import { InvestmentsTestIds } from '@/testIds'

interface Props {
  /**
   * Path prefix of the asset inside the surrounding form, e.g. `assets.0`.
   * Empty string when the form itself is a single asset.
   */
  prefix: string
  /** Index used to build stable testids. */
  index: number
  balanceLabel?: string
  balanceDescription?: string
}

type AssetError = { message?: string } | undefined

/**
 * Ativo / Tipo / Corretora / Saldo atual / Quantidade fields for one asset.
 * Reads the form via `useFormContext`, so it works both standalone and inside
 * a `useFieldArray` list.
 */
export function AssetFields({ prefix, index, balanceLabel = 'Saldo atual', balanceDescription }: Props) {
  const { control, register, getFieldState, formState } = useFormContext<FieldValues>()
  const path = (field: string) => (prefix ? `${prefix}.${field}` : field) as FieldPath<FieldValues>
  const errorOf = (field: string) => (getFieldState(path(field), formState).error as AssetError)?.message

  return (
    <Stack gap="sm">
      <TextInput
        label="Ativo"
        placeholder="Ex.: PETR4, CDB Banco X 110% CDI"
        required
        {...register(path('name'))}
        error={errorOf('name')}
        data-testid={InvestmentsTestIds.InputAssetName(index)}
      />

      <Group grow align="flex-start">
        <Controller
          control={control}
          name={path('asset_type')}
          render={({ field }) => (
            <Select
              label="Tipo"
              placeholder="Selecione"
              required
              searchable
              data={ASSET_TYPE_OPTIONS}
              value={(field.value as string) || null}
              onChange={(v) => field.onChange(v ?? '')}
              error={errorOf('asset_type')}
              comboboxProps={{ withinPortal: true }}
              renderOption={({ option }) => (
                <span data-testid={InvestmentsTestIds.OptionAssetType(option.value)}>{option.label}</span>
              )}
              data-testid={InvestmentsTestIds.SelectAssetType(index)}
            />
          )}
        />
        <Controller
          control={control}
          name={path('broker')}
          render={({ field }) => (
            <Autocomplete
              label="Corretora"
              placeholder="Ex.: XP Investimentos"
              data={BROKER_SUGGESTIONS}
              value={(field.value as string) ?? ''}
              onChange={field.onChange}
              comboboxProps={{ withinPortal: true }}
              renderOption={({ option }) => (
                <span data-testid={InvestmentsTestIds.OptionBroker(option.value)}>{option.value}</span>
              )}
              data-testid={InvestmentsTestIds.InputAssetBroker(index)}
            />
          )}
        />
      </Group>

      <Group grow align="flex-start">
        <Controller
          control={control}
          name={path('current_balance')}
          render={({ field }) => (
            <CurrencyInput
              label={balanceLabel}
              description={balanceDescription}
              value={(field.value as number) ?? 0}
              onChange={field.onChange}
              error={errorOf('current_balance')}
              data-testid={InvestmentsTestIds.InputAssetBalance(index)}
            />
          )}
        />
        <Controller
          control={control}
          name={path('quantity')}
          render={({ field }) => (
            <NumberInput
              label="Quantidade"
              min={0}
              decimalScale={8}
              decimalSeparator=","
              thousandSeparator="."
              allowNegative={false}
              value={(field.value as number) ?? 0}
              onChange={(v) => field.onChange(typeof v === 'number' ? v : Number(v) || 0)}
              error={errorOf('quantity')}
              data-testid={InvestmentsTestIds.InputAssetQuantity(index)}
            />
          )}
        />
      </Group>
    </Stack>
  )
}
