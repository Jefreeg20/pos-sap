sap.ui.define([
  "sap/ui/core/mvc/Controller",
  "sap/m/MessageBox",
  "sap/m/MessageToast"
], function (Controller, MessageBox, MessageToast) {
  "use strict";

  return Controller.extend("pos.sap.controller.Base", {
    api: function (path, options) {
      return this.getOwnerComponent().api(path, options);
    },

    ensureAuth: function () {
      var token = this.getOwnerComponent().getModel("app").getProperty("/token");
      if (!token) {
        this.getOwnerComponent().getRouter().navTo("login");
        return false;
      }
      return true;
    },

    onNav: function (oEvent) {
      var key = oEvent.getSource().data("route") || oEvent.getParameter("item").getKey();
      this.getOwnerComponent().getRouter().navTo(key);
    },

    onLogout: function () {
      localStorage.removeItem("posToken");
      var m = this.getOwnerComponent().getModel("app");
      m.setProperty("/token", "");
      m.setProperty("/user", null);
      m.setProperty("/cashSession", null);
      m.setProperty("/cart", []);
      this.getOwnerComponent().getRouter().navTo("login");
    },

    /** Formato montos estilo SAP B1: CLP 275,000.00 */
    fmtMoney: function (v) {
      return "CLP " + this.fmtAmount(v);
    },

    /** Solo número con miles y 2 decimales (comas) */
    fmtAmount: function (v) {
      var n = Number(v || 0);
      if (!isFinite(n)) n = 0;
      var neg = n < 0;
      n = Math.abs(n);
      var parts = n.toFixed(2).split(".");
      parts[0] = parts[0].replace(/\B(?=(\d{3})+(?!\d))/g, ",");
      return (neg ? "-" : "") + parts[0] + "." + parts[1];
    },

    showError: function (e) {
      MessageBox.error(e && e.message ? e.message : String(e));
    },

    toast: function (msg) {
      MessageToast.show(msg);
    },

    refreshCashSession: function () {
      var that = this;
      var app = this.getOwnerComponent().getModel("app");
      return this.api("/cash/current?registerId=" + (app.getProperty("/registerId") || 1))
        .then(function (s) {
          app.setProperty("/cashSession", s);
          return s;
        });
    },

    ensureCashOpen: function (msg) {
      var session = this.getOwnerComponent().getModel("app").getProperty("/cashSession");
      if (session) return true;
      var that = this;
      MessageBox.warning(msg || "Debe abrir caja para continuar.", {
        title: "Caja cerrada",
        actions: ["Abrir caja", MessageBox.Action.CANCEL],
        onClose: function (action) {
          if (action === "Abrir caja") {
            that.getOwnerComponent().getRouter().navTo("cash");
          }
        }
      });
      return false;
    }
  });
});
