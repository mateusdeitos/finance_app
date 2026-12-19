import { test, expect } from "@playwright/test";
import { InvestmentsPage } from "../pages/InvestmentsPage";
import { InvestmentsTestIds } from "@/testIds";
import type { Investments } from "@/types/investments";
import type { Transactions } from "@/types/transactions";
import { apiFetchAs, getAuthTokenForUser, openAuthedPage } from "../helpers/api";

function uniqueEmail(tag: string) {
  return `e2e-investments-${tag}-${Date.now()}-${Math.random().toString(36).slice(2, 6)}@dividim.local`;
}

async function listAccounts(token: string): Promise<Transactions.Account[]> {
  const res = await apiFetchAs(token, "/api/accounts");
  return (await res.json()) as Transactions.Account[];
}

async function listAssets(token: string): Promise<Investments.Asset[]> {
  const res = await apiFetchAs(token, "/api/investments/assets");
  return (await res.json()) as Investments.Asset[];
}

async function createAccount(token: string, name: string, initialBalance = 0) {
  const res = await apiFetchAs(token, "/api/accounts", {
    method: "POST",
    body: JSON.stringify({ name, initial_balance: initialBalance }),
  });
  return (await res.json()) as Transactions.Account;
}

async function createInvestmentAccount(token: string, name: string, asset: Investments.AssetInput) {
  const res = await apiFetchAs(token, "/api/investments/accounts", {
    method: "POST",
    body: JSON.stringify({ name, assets: [asset] }),
  });
  const account = (await res.json()) as Transactions.Account;
  const assets = (await listAssets(token)).filter((a) => a.account_id === account.id);
  return { account, asset: assets[0] };
}

test.describe("Investment accounts", () => {
  test("creates an investment account with an asset", async ({ browser }) => {
    const token = await getAuthTokenForUser(uniqueEmail("create"));
    const page = await openAuthedPage(browser, token);
    const investments = new InvestmentsPage(page);
    const name = `Corretora ${Date.now()}`;

    await investments.openNewInvestmentAccountForm();
    await investments.fillAccountName(name);
    const form = page.getByTestId(InvestmentsTestIds.InvestmentAccountForm);
    await investments.fillAsset(form, 0, {
      name: "PETR4",
      type: "acao",
      broker: "XP Investimentos",
      balanceCents: 100000,
      quantity: 10,
    });
    await investments.submitNewInvestmentAccount();

    const account = (await listAccounts(token)).find((a) => a.name === name);
    expect(account?.type).toBe("investment");
    expect(account?.initial_balance).toBe(100000);

    const [asset] = await listAssets(token);
    expect(asset).toMatchObject({ name: "PETR4", asset_type: "acao", broker: "XP Investimentos", account_id: account!.id });
    expect(asset.summary?.quantity).toBe(10);

    await investments.goto();
    await expect(investments.assetCard(asset.id).getByTestId(InvestmentsTestIds.AssetBalance(asset.id))).toContainText("1.000,00");
    await expect(page.getByTestId(InvestmentsTestIds.AccountCash(account!.id))).toContainText("0,00");

    await page.close();
  });

  test("converts an existing account into an investment account", async ({ browser }) => {
    const token = await getAuthTokenForUser(uniqueEmail("convert"));
    const name = `Reserva ${Date.now()}`;
    const existing = await createAccount(token, name, 50000);
    const page = await openAuthedPage(browser, token);
    const investments = new InvestmentsPage(page);

    const drawer = await investments.openConvertDrawer(name);
    await investments.fillAsset(drawer, 0, { name: "CDB Banco X", type: "cdb", balanceCents: 50000, quantity: 1 });
    await investments.confirmConvert(drawer);

    await expect(page).toHaveURL(/\/investments/);
    const account = (await listAccounts(token)).find((a) => a.id === existing.id);
    expect(account?.type).toBe("investment");
    expect(account?.initial_balance).toBe(50000);

    const [asset] = await listAssets(token);
    await expect(investments.assetCard(asset.id)).toBeVisible();
    await expect(page.getByTestId(InvestmentsTestIds.AccountTotal(existing.id))).toContainText("500,00");

    await page.close();
  });

  test("converts an account registering the difference as appreciation", async ({ browser }) => {
    const token = await getAuthTokenForUser(uniqueEmail("convert-adjust"));
    const name = `Corretora ${Date.now()}`;
    const existing = await createAccount(token, name, 50000);
    const page = await openAuthedPage(browser, token);
    const investments = new InvestmentsPage(page);

    const drawer = await investments.openConvertDrawer(name);
    await investments.fillAsset(drawer, 0, { name: "PETR4", type: "acao", balanceCents: 60000, quantity: 10 });
    await expect(drawer.getByTestId(InvestmentsTestIds.ConvertAccountBalance)).toContainText("500,00");
    await expect(drawer.getByTestId(InvestmentsTestIds.ConvertAssetsTotal)).toContainText("600,00");
    await expect(drawer.getByTestId(InvestmentsTestIds.ConvertDifference)).toContainText("100,00");
    await investments.setAdjustBalance(drawer, true);
    await investments.confirmConvert(drawer);

    await expect(page).toHaveURL(/\/investments/);
    const [asset] = await listAssets(token);
    expect(asset.initial_balance).toBe(50000);
    expect(asset.summary?.appreciation).toBe(10000);
    expect(asset.summary?.current_balance).toBe(60000);
    await expect(page.getByTestId(InvestmentsTestIds.AccountCash(existing.id))).toContainText("0,00");
    await expect(page.getByTestId(InvestmentsTestIds.AccountCash(existing.id))).not.toContainText("100,00");

    await page.close();
  });

  test("registers contribution, appreciation and dividends, and deletes a movement", async ({ browser }) => {
    const token = await getAuthTokenForUser(uniqueEmail("movements"));
    const checking = await createAccount(token, `Conta corrente ${Date.now()}`);
    const { account, asset } = await createInvestmentAccount(token, `Corretora ${Date.now()}`, {
      name: "BOVA11",
      asset_type: "etf",
      current_balance: 100000,
      quantity: 10,
    });
    const page = await openAuthedPage(browser, token);
    const investments = new InvestmentsPage(page);
    await investments.goto();

    await investments.registerMovement(asset.id, "contribution", { amountCents: 50000, accountId: checking.id, quantity: 5 });
    await investments.registerMovement(asset.id, "appreciation", { amountCents: 5000 });
    await investments.registerMovement(asset.id, "dividend", { amountCents: 1000 });

    const card = investments.assetCard(asset.id);
    await expect(card.getByTestId(InvestmentsTestIds.AssetBalance(asset.id))).toContainText("1.550,00");
    await expect(card.getByTestId(InvestmentsTestIds.AssetQuantity(asset.id))).toHaveText("15");
    await expect(page.getByTestId(InvestmentsTestIds.AccountTotal(account.id))).toContainText("1.560,00");
    await expect(page.getByTestId(InvestmentsTestIds.AccountCash(account.id))).toContainText("10,00");

    const [summary] = (await listAssets(token)).map((a) => a.summary);
    expect(summary).toMatchObject({ contributions: 50000, appreciation: 5000, dividends: 1000, current_balance: 155000 });

    // The contribution is a regular transfer out of the checking account.
    const movementsRes = await apiFetchAs(token, `/api/investments/assets/${asset.id}/movements`);
    const movements = (await movementsRes.json()) as Investments.Movement[];
    const contribution = movements.find((m) => m.kind === "contribution")!;
    expect(contribution.counterpart_account_id).toBe(checking.id);

    const history = await investments.openHistory(asset.id);
    await expect(history.getByTestId(InvestmentsTestIds.MovementRow(contribution.id))).toBeVisible();
    await history.getByTestId(InvestmentsTestIds.BtnDeleteMovement(contribution.id)).click();
    await expect(history.getByTestId(InvestmentsTestIds.MovementRow(contribution.id))).not.toBeVisible();

    await expect.poll(async () => (await listAssets(token))[0].summary?.current_balance).toBe(105000);

    await page.close();
  });

  test("links a transfer made before the conversion as a contribution and unlinks it", async ({ browser }) => {
    const token = await getAuthTokenForUser(uniqueEmail("link"));
    const checking = await createAccount(token, `Conta corrente ${Date.now()}`, 200000);
    const brokerage = await createAccount(token, `Corretora ${Date.now()}`);

    // R$ 1.000 deposited two days ago, worth R$ 1.200 when the account is converted.
    const twoDaysAgo = new Date(Date.now() - 2 * 24 * 60 * 60 * 1000).toISOString().slice(0, 10);
    const transferRes = await apiFetchAs(token, "/api/transactions", {
      method: "POST",
      body: JSON.stringify({
        transaction_type: "transfer",
        account_id: checking.id,
        destination_account_id: brokerage.id,
        amount: 100000,
        date: twoDaysAgo,
        description: "Depósito na corretora",
      }),
    });
    expect(transferRes.ok).toBe(true);
    const convertRes = await apiFetchAs(token, `/api/investments/accounts/${brokerage.id}/convert`, {
      method: "POST",
      body: JSON.stringify({ assets: [{ name: "CDB Antigo", asset_type: "cdb", current_balance: 120000, quantity: 1 }] }),
    });
    expect(convertRes.ok).toBe(true);
    const [asset] = await listAssets(token);
    const linkableRes = await apiFetchAs(token, `/api/investments/assets/${asset.id}/linkable-transfers`);
    const [transfer] = (await linkableRes.json()) as Investments.LinkableTransfer[];
    expect(transfer).toMatchObject({ kind: "contribution", amount: 100000, before_registration: true });

    const page = await openAuthedPage(browser, token);
    const investments = new InvestmentsPage(page);
    await investments.goto();

    const drawer = await investments.openLinkTransfers(asset.id);
    await investments.selectTransferToLink(drawer, transfer.transaction_id);
    await expect(drawer.getByTestId(InvestmentsTestIds.LinkRemaining)).toContainText("200,00");
    await investments.setRemainingIsGain(drawer, true);
    await investments.confirmLinkTransfers(drawer);

    const [linked] = await listAssets(token);
    expect(linked).toMatchObject({ initial_balance: 20000, initial_invested: 0 });
    expect(linked.summary).toMatchObject({ current_balance: 120000, invested: 100000, contributions: 100000 });
    const card = investments.assetCard(asset.id);
    await expect(card.getByTestId(InvestmentsTestIds.AssetBalance(asset.id))).toContainText("1.200,00");
    await expect(card.getByTestId(InvestmentsTestIds.AssetResult(asset.id))).toContainText("200,00");
    await expect(card.getByTestId(InvestmentsTestIds.AssetResult(asset.id))).toContainText("20,00%");

    const movementsRes = await apiFetchAs(token, `/api/investments/assets/${asset.id}/movements`);
    const [movement] = (await movementsRes.json()) as Investments.Movement[];
    expect(movement.counterpart_account_id).toBe(checking.id);

    const history = await investments.openHistory(asset.id);
    await history.getByTestId(InvestmentsTestIds.BtnUnlinkMovement(movement.id)).click();
    await expect(history.getByTestId(InvestmentsTestIds.MovementRow(movement.id))).not.toBeVisible();
    await expect.poll(async () => (await listAssets(token))[0].initial_balance).toBe(120000);

    // The transfer itself was kept.
    const linkableAgain = await apiFetchAs(token, `/api/investments/assets/${asset.id}/linkable-transfers`);
    expect(((await linkableAgain.json()) as Investments.LinkableTransfer[]).length).toBe(1);

    await page.close();
  });
});
