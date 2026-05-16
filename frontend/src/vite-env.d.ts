/// <reference types="vite/client" />

interface ImportMetaEnv {
  /** 路径前缀，例如生产环境 "/team/v1/"。dev 默认 "/" */
  readonly VITE_BASE_PATH?: string;
  /** API 基础 URL，例如生产 "/team/v1/api"。dev 默认 "/api" */
  readonly VITE_API_BASE_URL?: string;
}

interface ImportMeta {
  readonly env: ImportMetaEnv;
}
