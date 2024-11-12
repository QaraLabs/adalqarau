window.onload = function () {
  window.ui = SwaggerUIBundle({
    urls: [
      { url: "/swagger/contract.swagger.json", name: "Contract API" },
      { url: "/swagger/customer_supplier_pair.swagger.json", name: "Customer-Supplier Pair API" },
      { url: "/swagger/problematic_contract.swagger.json", name: "Problematic Contract API" }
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
