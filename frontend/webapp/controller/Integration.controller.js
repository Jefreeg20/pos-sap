sap.ui.define([
  "pos/sap/controller/Base.controller",
  "sap/ui/model/json/JSONModel",
  "sap/m/MessageBox"
], function (Base, JSONModel, MessageBox) {
  "use strict";

  return Base.extend("pos.sap.controller.Integration", {
    onInit: function () {
      this.getView().setModel(new JSONModel({
        settings: {},
        status: {},
        logs: []
      }), "b1");
      this.getOwnerComponent().getRouter().getRoute("integration").attachPatternMatched(this._onMatched, this);
    },

    _onMatched: function () {
      if (!this.ensureAuth()) return;
      this.reload();
    },

    reload: function () {
      var that = this;
      Promise.all([
        this.api("/b1/settings"),
        this.api("/b1/logs")
      ]).then(function (res) {
        var m = that.getView().getModel("b1");
        var settings = res[0].settings || {};
        // Prefill demo BELCAM / SBOWI si vacío
        if (!settings.baseUrl) settings.baseUrl = "https://SAPSERVER:50000/b1s/v1";
        if (!settings.companyDB) settings.companyDB = "SBOWI";
        if (!settings.userName) settings.userName = "manager";
        if (!settings.warehouse) settings.warehouse = "01";
        if (!settings.taxCode || settings.taxCode === "IGV") settings.taxCode = "IVA";
        settings.insecureTLS = settings.insecureTLS !== false;
        m.setProperty("/settings", settings);
        m.setProperty("/status", res[0].status || {});
        m.setProperty("/logs", res[1] || []);
      }).catch(that.showError.bind(that));
    },

    onSave: function () {
      var that = this;
      var s = this.getView().getModel("b1").getProperty("/settings");
      this.api("/b1/settings", { method: "POST", body: JSON.stringify(s) })
        .then(function () {
          that.toast("Configuración guardada");
          that.reload();
        })
        .catch(this.showError.bind(this));
    },

    onTest: function () {
      var that = this;
      this.api("/b1/test", { method: "POST", body: "{}" })
        .then(function (r) {
          MessageBox.success(r.message || "OK");
          that.reload();
        })
        .catch(this.showError.bind(this));
    },

    onSyncItems: function () { this._sync("items"); },
    onSyncCustomers: function () { this._sync("customers"); },
    onSyncAll: function () { this._sync("all"); },

    _sync: function (scope) {
      var that = this;
      this.api("/b1/sync", { method: "POST", body: JSON.stringify({ scope: scope }) })
        .then(function (r) {
          var msg = "Sync OK";
          if (r.items != null) msg += " · Items: " + r.items;
          if (r.customers != null) msg += " · Clientes: " + r.customers;
          MessageBox.success(msg);
          that.reload();
        })
        .catch(this.showError.bind(this));
    },

    onGoHome: function () { this.getOwnerComponent().getRouter().navTo("home"); },
    onGoPOS: function () { this.getOwnerComponent().getRouter().navTo("pos"); },
    onGoCash: function () { this.getOwnerComponent().getRouter().navTo("cash"); },
    onGoPayments: function () { this.getOwnerComponent().getRouter().navTo("payments"); },
    onGoReturns: function () { this.getOwnerComponent().getRouter().navTo("returns"); },
    onGoInventory: function () { this.getOwnerComponent().getRouter().navTo("inventory"); },
    onGoDocuments: function () { this.getOwnerComponent().getRouter().navTo("documents"); },
    onGoIntegration: function () { this.getOwnerComponent().getRouter().navTo("integration"); }
  });
});
