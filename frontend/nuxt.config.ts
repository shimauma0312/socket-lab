// https://nuxt.com/docs/api/configuration/nuxt-config
export default defineNuxtConfig({
  compatibilityDate: '2025-07-15',
  devtools: { enabled: true },
  css: ['./app/assets/css/main.css'],
  runtimeConfig: {
    // SSR(サーバー側)から使うURL。NUXT_API_BASE_INTERNALで上書き。空ならpublic.apiBaseを使う
    apiBaseInternal: '',
    public: {
      // ブラウザから使うURL。NUXT_PUBLIC_API_BASEで上書き
      apiBase: 'http://localhost:18080'
    }
  }
})
