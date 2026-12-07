sap.ui.define([
  "pos/sap/controller/Base.controller",
  "sap/ui/model/json/JSONModel"
], function (Base, JSONModel) {
  "use strict";

  return Base.extend("pos.sap.controller.Payments", {
    onInit: function () {
      this.getView().setModel(new JSONModel({
        openDocs: [], payments: [], selectedCustomerName: "-", selectedCustomerId: null, selectedDocId: null
      }), "pay");
      this.getOwnerComponent().getRouter().getRoute("payments").attachPatternMatched(this._onMatched, this);
    },

    _onMatched: function () {
      if (!this.ensureAuth()) return;
      var that = this;
      this.refreshCashSession();
      Promise.all([
        this.api("/documents?type=invoice"),
        this.api("/payments")
      ]).then(function (res) {
        var open = (res[0] || []).filter(function (d) { return d.status === "open" && d.balance > 0; });
        that.getView().getModel("pay").setProperty("/openDocs", open);
        that.getView().getModel("pay").setProperty("/payments", res[1]);
      }).catch(that.showError.bind(that));
    },

    onDocChange: function (oEvent) {
      var key = oEvent.getSource().getSelectedKey();
      var docs = this.getView().getModel("pay").getProperty("/openDocs") || [];
      var doc = docs.find(function (d) { return String(d.id) === String(key); });
      if (!doc) return;
      var m = this.getView().getModel("pay");
      m.setProperty("/selectedDocId", doc.id);
      m.setProperty("/selectedCustomerId", doc.customerId);
      m.setProperty("/selectedCustomerName", doc.customerName);
      this.byId("payAmount").setValue(String(doc.balance));
      this.byId("payReceived").setValue(String(doc.balance));
    },

    onSavePayment: function () {
      var that = this;
      var m = this.getView().getModel("pay");
      var session = this.getOwnerComponent().getModel("app").getProperty("/cashSession");
      var amount = parseFloat(this.byId("payAmount").getValue());
      var received = parseFloat(this.byId("payReceived").getValue());
      var custId = m.getProperty("/selectedCustomerId");
      var docId = m.getProperty("/selectedDocId");
      if (!custId || !amount) {
        this.showError({ message: "Seleccione factura y monto" });
        return;
      }
      this.api("/payments", {
        method: "POST",
        body: JSON.stringify({
          customerId: custId,
          documentId: docId,
          cashSessionId: session ? session.id : null,
          paymentMethod: this.byId("payMethod").getSelectedKey(),
          amount: amount,
          receivedAmount: received,
          reference: this.byId("payRef").getValue()
        })
      }).then(function () {
        that.toast("Pago registrado");
        that._onMatched();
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
