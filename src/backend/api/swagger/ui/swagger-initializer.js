window.onload = function() {
  window.ui = SwaggerUIBundle({
    urls: [

      { url: "/swagger/openapi.yaml", name: "openapi.yaml" }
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
