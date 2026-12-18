import { ActionIcon, Button, Divider, Group, Paper, Stack, Text } from '@mantine/core'
import { IconPlus, IconTrash } from '@tabler/icons-react'
import { useFieldArray, useFormContext } from 'react-hook-form'
import { AssetFields } from './AssetFields'
import { emptyAsset, type AssetFormValues } from './assetSchema'
import { InvestmentsTestIds } from '@/testIds'

interface Props {
  balanceDescription?: string
}

/** Editable list of assets (at least one) bound to the `assets` field. */
export function AssetListFields({ balanceDescription }: Props) {
  const { control, formState } = useFormContext<{ assets: AssetFormValues[] }>()
  const { fields, append, remove } = useFieldArray({ control, name: 'assets' })
  const listError = formState.errors.assets?.root?.message ?? formState.errors.assets?.message

  return (
    <Stack gap="sm">
      <Divider label="Ativos" labelPosition="left" />
      {fields.map((field, index) => (
        <Paper key={field.id} withBorder radius="md" p="sm" data-testid={InvestmentsTestIds.AssetFieldset(index)}>
          <Stack gap="xs">
            {fields.length > 1 && (
              <Group justify="space-between">
                <Text size="sm" fw={600}>Ativo {index + 1}</Text>
                <ActionIcon
                  variant="subtle"
                  color="red"
                  onClick={() => remove(index)}
                  aria-label="Remover ativo"
                  data-testid={InvestmentsTestIds.BtnRemoveAsset(index)}
                >
                  <IconTrash size={16} />
                </ActionIcon>
              </Group>
            )}
            <AssetFields prefix={`assets.${index}`} index={index} balanceDescription={balanceDescription} />
          </Stack>
        </Paper>
      ))}
      {listError && <Text size="sm" c="red">{listError}</Text>}
      <Button
        variant="light"
        leftSection={<IconPlus size={16} />}
        onClick={() => append(emptyAsset())}
        data-testid={InvestmentsTestIds.BtnAddAsset}
      >
        Adicionar ativo
      </Button>
    </Stack>
  )
}
