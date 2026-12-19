export namespace Investments {
  export type AccountType = "checking" | "investment";

  export type AssetType =
    | "cdb"
    | "lci"
    | "lca"
    | "tesouro_direto"
    | "acao"
    | "fii"
    | "etf"
    | "bdr"
    | "fundo"
    | "debenture"
    | "cri_cra"
    | "poupanca"
    | "previdencia"
    | "cripto"
    | "outro";

  /**
   * - contribution (aporte): transfer from another account into the asset
   * - withdrawal (resgate): transfer from the asset to another account
   * - appreciation (valorização): income, increases the position
   * - depreciation (desvalorização): expense, decreases the position
   * - dividend (dividendos): income paid as cash, does not change the position
   */
  export type MovementKind = "contribution" | "withdrawal" | "appreciation" | "depreciation" | "dividend";

  export interface AssetSummary {
    /** cents */
    current_balance: number;
    quantity: number;
    /** cents — invested principal: initial_invested + contributions − withdrawals */
    invested: number;
    contributions: number;
    withdrawals: number;
    appreciation: number;
    depreciation: number;
    dividends: number;
  }

  export interface Asset {
    id: number;
    user_id: number;
    account_id: number;
    name: string;
    asset_type: AssetType;
    broker?: string;
    /** cents — position informed when the asset was registered */
    initial_balance: number;
    /** cents — invested principal within initial_balance (the rest is return before registration) */
    initial_invested: number;
    initial_quantity: number;
    created_at?: string;
    updated_at?: string;
    summary?: AssetSummary;
  }

  export interface AssetInput {
    name: string;
    asset_type: AssetType;
    broker?: string;
    /** cents — saldo atual */
    current_balance: number;
    quantity: number;
  }

  export interface CreateAssetPayload extends AssetInput {
    add_to_account_balance: boolean;
  }

  export interface CreateAccountPayload {
    name: string;
    description?: string;
    avatar_background_color?: string;
    assets: AssetInput[];
  }

  export interface ConvertAccountPayload {
    assets: AssetInput[];
    /** Registers the difference between the assets and the account balance as appreciation/depreciation. */
    adjust_balance: boolean;
  }

  /** An existing transfer into (contribution) or out of (withdrawal) the account, not linked to any asset. */
  export interface LinkableTransfer {
    transaction_id: number;
    kind: Extract<MovementKind, "contribution" | "withdrawal">;
    /** cents */
    amount: number;
    date: string;
    description: string;
    counterpart_account_id?: number;
    /** dated on or before the asset registration day: already part of the informed balance */
    before_registration: boolean;
  }

  export interface LinkTransfersPayload {
    transaction_ids: number[];
    remaining_is_gain: boolean;
  }

  export interface Movement {
    id: number;
    asset_id: number;
    transaction_id: number;
    kind: MovementKind;
    quantity?: number;
    amount: number;
    date: string;
    description: string;
    counterpart_account_id?: number;
    created_at?: string;
  }

  export interface CreateMovementPayload {
    kind: MovementKind;
    /** cents */
    amount: number;
    /** YYYY-MM-DD */
    date: string;
    description?: string;
    /** origin (contribution) or destination (withdrawal) account */
    account_id?: number;
    category_id?: number;
    quantity?: number;
  }
}
