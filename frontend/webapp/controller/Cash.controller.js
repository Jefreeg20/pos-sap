sap.ui.define([
  "pos/sap/controller/Base.controller",
  "sap/ui/model/json/JSONModel",
  "sap/m/MessageBox"
], function (Base, JSONModel, MessageBox) {
  "use strict";

  return Base.extend("pos.sap.controller.Cash", {
    onInit: function () {
      this.getView().setModel(new JSONModel({ registers: [], sessions: [], registerId: 1 }), "cash");
      this.getOwnerComponent().getRouter().getRoute("cash").attachPatternMatched(this._onMatched, this);
    },

    _onMatched: function () {
      if (!this.ensureAuth()) return;
      var that = this;
      this.refreshCashSession();
      Promise.all([
        this.api("/registers"),
        this.api("/cash/sessions")
      ]).then(function (res) {
        that.getView().getModel("cash").setProperty("/registers", res[0]);
        that.getView().getModel("cash").setProperty("/sessions", res[1]);
        if (res[0].length) {
          that.getView().getModel("cash").setProperty("/registerId", String(res[0][0].id));
        }
      }).catch(that.showError.bind(that));
    },

    onOpenCash: function () {
      var that = this;
      var registerId = parseInt(this.byId("registerSelect").getSelectedKey(), 10);
      var amount = parseFloat(this.byId("openAmount").getValue() || "0");
      var notes = this.byId("openNotes").getValue();
      this.api("/cash/open", {
        method: "POST",
        body: JSON.stringify({ registerId: registerId, openingAmount: amount, notes: notes })
      }).then(function (s) {
        that.getOwnerComponent().getModel("app").setProperty("/cashSession", s);
        that.getOwnerComponent().getModel("app").setProperty("/registerId", registerId);
        that.toast("Caja abierta");
        that._onMatched();
        MessageBox.success("Caja abierta. Continúe con el cobro en el POS.", {
          title: "Paso 1 listo",
          actions: ["Ir a cobrar", MessageBox.Action.CLOSE],
          onClose: function (action) {
            if (action === "Ir a cobrar") {
              that.getOwnerComponent().getRouter().navTo("pos");
            }
          }
        });
      }).catch(this.showError.bind(this));
    },

    onCloseCash: function () {
      var that = this;
      var session = this.getOwnerComponent().getModel("app").getProperty("/cashSession");
      if (!session) {
        this.showError({ message: "No hay sesión abierta" });
        return;
      }
      var amount = parseFloat(this.byId("closeAmount").getValue() || "0");
      var notes = this.byId("closeNotes").getValue();
      this.api("/cash/close", {
        method: "POST",
        body: JSON.stringify({ sessionId: session.id, closingAmount: amount, notes: notes })
      }).then(function (s) {
        that.getOwnerComponent().getModel("app").setProperty("/cashSession", null);
        var diff = s && s.differenceAmount != null ? s.differenceAmount : 0;
        that.toast("Caja cerrada");
        that._onMatched();
        MessageBox.success(
          "Cierre registrado.\nEsperado: " + that.fmtMoney(s.expectedAmount) +
          "\nContado: " + that.fmtMoney(s.closingAmount) +
          "\nDiferencia: " + that.fmtMoney(diff),
          { title: "Paso 4 listo · Caja cerrada" }
        );
      }).catch(this.showError.bind(this));
    },

    onGoHome: function () { this.getOwnerComponent().getRouter().navTo("home"); },
    onGoPOS: function () { this.getOwnerComponent().getRouter().navTo("pos"); },
    onGoCash: function () { this.getOwnerComponent().getRouter().navTo("cash"); },
    onGoPayments: function () { this.getOwnerComponent().getRouter().navTo("payments"); },
    onGoReturns: function () { this.getOwnerComponent().getRouter().navTo("returns"); },
    onGoInventory: function () { this.getOwnerComponent().getRouter().navTo("inventory"); },
    onGoDocuments: function () { this.getOwnerComponent().getRouter().navTo("documents"); }
  });
});
