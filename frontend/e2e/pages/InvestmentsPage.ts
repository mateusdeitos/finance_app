import { type Page, type Locator, expect } from '@playwright/test'
import { AccountsTestIds, InvestmentsTestIds } from '@/testIds'
import {
  AutocompleteField,
  CheckboxField,
  CurrencyField,
  NumberField,
  SegmentedField,
  SelectField,
  SwitchField,
  TextField,
} from '../helpers/formFields'

export interface AssetFormInput {
  name: string
  type: string
  broker?: string
  balanceCents: number
  quantity?: number
}

export interface MovementInput {
  amountCents: number
  /** origin (contribution) or destination (withdrawal) account id */
  accountId?: number
  quantity?: number
  description?: string
}

export class InvestmentsPage {
  readonly page: Page

  constructor(page: Page) {
    this.page = page
  }

  async goto() {
    await this.page.goto('/investments')
    await expect(this.page.getByTestId(InvestmentsTestIds.Page)).toBeVisible()
  }

  // ─── Accounts page entry points ──────────────────────────────────────────

  async openNewInvestmentAccountForm() {
    await this.page.goto('/accounts')
    await this.page.getByTestId(AccountsTestIds.BtnNew).first().click()
    const drawer = this.page.getByTestId(AccountsTestIds.Drawer)
    await new SegmentedField(drawer, InvestmentsTestIds.SegmentAccountType).pick(
      InvestmentsTestIds.SegmentAccountTypeOption('investment'),
    )
    await expect(drawer.getByTestId(InvestmentsTestIds.InvestmentAccountForm)).toBeVisible()
  }

  async fillAccountName(name: string) {
    const form = this.page.getByTestId(InvestmentsTestIds.InvestmentAccountForm)
    await new TextField(form, InvestmentsTestIds.InputAccountName).fill(name)
  }

  /** Fills the asset at `index` inside `root` (a drawer or form). */
  async fillAsset(root: Locator, index: number, asset: AssetFormInput) {
    await new TextField(root, InvestmentsTestIds.InputAssetName(index)).fill(asset.name)
    await new SelectField(root, InvestmentsTestIds.SelectAssetType(index)).pick(
      InvestmentsTestIds.OptionAssetType(asset.type),
    )
    if (asset.broker) {
      await new AutocompleteField(root, InvestmentsTestIds.InputAssetBroker(index)).pickSuggestion(
        asset.broker.slice(0, 3),
        InvestmentsTestIds.OptionBroker(asset.broker),
      )
    }
    await new CurrencyField(root, InvestmentsTestIds.InputAssetBalance(index)).fillCents(asset.balanceCents)
    if (asset.quantity != null) {
      await new NumberField(root, InvestmentsTestIds.InputAssetQuantity(index)).fill(asset.quantity)
    }
  }

  async submitNewInvestmentAccount() {
    const drawer = this.page.getByTestId(AccountsTestIds.Drawer)
    await drawer.getByTestId(InvestmentsTestIds.BtnSaveAccount).click()
    await expect(drawer.getByTestId(InvestmentsTestIds.AlertFormError)).not.toBeVisible()
    await expect(drawer).not.toBeVisible({ timeout: 10000 })
  }

  async openConvertDrawer(accountName: string): Promise<Locator> {
    await this.page.goto('/accounts')
    await this.page
      .locator(`[data-account-name="${accountName}"]`)
      .getByTestId(InvestmentsTestIds.BtnConvertAccount)
      .click()
    const drawer = this.page.getByTestId(InvestmentsTestIds.ConvertDrawer)
    await expect(drawer).toBeVisible()
    return drawer
  }

  async setAdjustBalance(drawer: Locator, on: boolean) {
    await new SwitchField(drawer, InvestmentsTestIds.SwitchAdjustBalance).set(on)
  }

  async confirmConvert(drawer: Locator) {
    await drawer.getByTestId(InvestmentsTestIds.BtnConfirmConvert).click()
    await expect(drawer.getByTestId(InvestmentsTestIds.AlertFormError)).not.toBeVisible()
    await expect(drawer).not.toBeVisible({ timeout: 10000 })
  }

  // ─── Investments page ────────────────────────────────────────────────────

  accountSection(accountId: number): Locator {
    return this.page.getByTestId(InvestmentsTestIds.AccountSection(accountId))
  }

  assetCard(assetId: number): Locator {
    return this.page.getByTestId(InvestmentsTestIds.AssetCard(assetId))
  }

  async registerMovement(assetId: number, kind: string, input: MovementInput) {
    const card = this.assetCard(assetId)
    if (kind === 'withdrawal') {
      await card.getByTestId(InvestmentsTestIds.BtnAssetMenu(assetId)).click()
      await this.page.getByTestId(InvestmentsTestIds.BtnAssetMovement(assetId, kind)).click()
    } else {
      await card.getByTestId(InvestmentsTestIds.BtnAssetMovement(assetId, kind)).click()
    }

    const drawer = this.page.getByTestId(InvestmentsTestIds.MovementDrawer)
    await expect(drawer).toBeVisible()
    await new CurrencyField(drawer, InvestmentsTestIds.InputMovementAmount).fillCents(input.amountCents)
    if (input.accountId != null) {
      await new SelectField(drawer, InvestmentsTestIds.SelectMovementAccount).pick(
        InvestmentsTestIds.OptionMovementAccount(input.accountId),
      )
    }
    if (input.description) {
      await new TextField(drawer, InvestmentsTestIds.InputMovementDescription).fill(input.description)
    }
    if (input.quantity != null) {
      await new NumberField(drawer, InvestmentsTestIds.InputMovementQuantity).fill(input.quantity)
    }
    await drawer.getByTestId(InvestmentsTestIds.BtnSaveMovement).click()
    await expect(drawer.getByTestId(InvestmentsTestIds.AlertFormError)).not.toBeVisible()
    await expect(drawer).not.toBeVisible({ timeout: 10000 })
  }

  async openLinkTransfers(assetId: number): Promise<Locator> {
    await this.assetCard(assetId).getByTestId(InvestmentsTestIds.BtnAssetMenu(assetId)).click()
    await this.page.getByTestId(InvestmentsTestIds.BtnAssetLinkTransfers(assetId)).click()
    const drawer = this.page.getByTestId(InvestmentsTestIds.LinkTransfersDrawer)
    await expect(drawer).toBeVisible()
    return drawer
  }

  async selectTransferToLink(drawer: Locator, transactionId: number) {
    await new CheckboxField(drawer, InvestmentsTestIds.CheckboxLinkTransfer(transactionId)).set(true)
  }

  async setRemainingIsGain(drawer: Locator, on: boolean) {
    await new SwitchField(drawer, InvestmentsTestIds.SwitchRemainingIsGain).set(on)
  }

  async confirmLinkTransfers(drawer: Locator) {
    await drawer.getByTestId(InvestmentsTestIds.BtnConfirmLinkTransfers).click()
    await expect(drawer.getByTestId(InvestmentsTestIds.AlertFormError)).not.toBeVisible()
    await expect(drawer).not.toBeVisible({ timeout: 10000 })
  }

  async openHistory(assetId: number): Promise<Locator> {
    await this.assetCard(assetId).getByTestId(InvestmentsTestIds.BtnAssetMenu(assetId)).click()
    await this.page.getByTestId(InvestmentsTestIds.BtnAssetHistory(assetId)).click()
    const drawer = this.page.getByTestId(InvestmentsTestIds.HistoryDrawer)
    await expect(drawer).toBeVisible()
    return drawer
  }
}
