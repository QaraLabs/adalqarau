window.onload = function() {
  window.ui = SwaggerUIBundle({
    urls: [

      { url: "/swagger/auth/auth.swagger.json", name: "auth.swagger.json" },
      { url: "/swagger/contract_diff/contract_diff.swagger.json", name: "contract_diff.swagger.json" },
      { url: "/swagger/customer_supplier_pair/customer_supplier_pair.swagger.json", name: "customer_supplier_pair.swagger.json" },
      { url: "/swagger/monitoring/monitoring.swagger.json", name: "monitoring.swagger.json" },
      { url: "/swagger/problematic_contract/problematic_contract.swagger.json", name: "problematic_contract.swagger.json" },
      { url: "/swagger/shared/shared.swagger.json", name: "shared.swagger.json" },
      { url: "/swagger/unload_excel/unload_excel.swagger.json", name: "unload_excel.swagger.json" }
    ],
    dom_id: '#swagger-ui',
    deepLinking: true,
    presets: [
      SwaggerUIBundle.presets.apis,
      SwaggerUIStandalonePreset
    ],
    layout: "StandaloneLayout"
  });
};
