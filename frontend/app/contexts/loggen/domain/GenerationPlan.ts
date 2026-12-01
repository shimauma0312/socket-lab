/** 何件を何ミリ秒間隔で生成するか。値の範囲はバックエンドで検証する */
export interface GenerationPlan {
  readonly count: number
  readonly intervalMs: number
}
