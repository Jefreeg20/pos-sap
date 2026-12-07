sap.ui.define([
  "pos/sap/controller/Base.controller",
  "sap/ui/model/json/JSONModel",
  "sap/m/MessageBox"
], function (Base, JSONModel, MessageBox) {
  "use strict";

  return Base.extend("pos.sap.controller.Home", {
    onInit: function () {
      this.getView().setModel(new JSONModel({
        todayInvoices: 0,
        todayAmount: 0,
        todayPayments: 0,
        lowStock: 0,
        b1Enabled: false,
        b1Ok: false,
        b1Company: ""
      }), "dash");
      this.getOwnerComponent().getRouter().getRoute("home").attachPatternMatched(this._onMatched, this);
    },

    _onMatched: function () {
      if (!this.ensureAuth()) return;
      var that = this;
      this.refreshCashSession().then(function (session) {
        if (!session) {
          MessageBox.information(
            "Para operar el POS debe abrir caja primero.\n\nFlujo: Abrir caja → Cobrar → Devolución (opcional) → Cerrar caja.",
            {
              title: "Apertura de caja requerida",
              actions: [MessageBox.Action.OK],
              onClose: function () {
                that.getOwnerComponent().getRouter().navTo("cash");
              }
            }
          );
        }
      });
      this.api("/dashboard").then(function (d) {
        that.getView().getModel("dash").setData(Object.assign(
          that.getView().getModel("dash").getData(),
          d || {}
        ));
      }).catch(that.showError.bind(that));
      this.api("/b1/settings").then(function (r) {
        var st = r.status || {};
        var s = r.settings || {};
        that.getView().getModel("dash").setProperty("/b1Enabled", !!st.enabled);
        that.getView().getModel("dash").setProperty("/b1Company", s.companyDB || "");
        that.getView().getModel("dash").setProperty("/b1Ok", !!st.loggedIn || !!st.enabled);
      }).catch(function () {});
    },

    onStartFlow: function () {
      var session = this.getOwnerComponent().getModel("app").getProperty("/cashSession");
      this.getOwnerComponent().getRouter().navTo(session ? "pos" : "cash");
    },

    onGoHome: function () { this.getOwnerComponent().getRouter().navTo("home"); },
    onGoPOS: function () {
      if (!this.ensureCashOpen("Debe abrir caja antes de vender.")) return;
      this.getOwnerComponent().getRouter().navTo("pos");
    },
    onGoCash: function () { this.getOwnerComponent().getRouter().navTo("cash"); },
    onGoPayments: function () {
      if (!this.ensureCashOpen("Debe abrir caja antes de registrar pagos.")) return;
      this.getOwnerComponent().getRouter().navTo("payments");
    },
    onGoReturns: function () {
      if (!this.ensureCashOpen("Debe abrir caja antes de hacer devoluciones.")) return;
      this.getOwnerComponent().getRouter().navTo("returns");
    },
    onGoInventory: function () { this.getOwnerComponent().getRouter().navTo("inventory"); },
    onGoDocuments: function () { this.getOwnerComponent().getRouter().navTo("documents"); },
    onGoIntegration: function () { this.getOwnerComponent().getRouter().navTo("integration"); }
  });
});
