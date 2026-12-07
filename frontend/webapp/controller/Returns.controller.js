sap.ui.define([
  "pos/sap/controller/Base.controller",
  "sap/ui/model/json/JSONModel"
], function (Base, JSONModel) {
  "use strict";

  return Base.extend("pos.sap.controller.Returns", {
    onInit: function () {
      this.getView().setModel(new JSONModel({
        invoices: [], creditNotes: [], lines: [], selectedId: null
      }), "ret");
      this.getOwnerComponent().getRouter().getRoute("returns").attachPatternMatched(this._onMatched, this);
    },

    _onMatched: function () {
      if (!this.ensureAuth()) return;
      var that = this;
      this.refreshCashSession().then(function (session) {
        if (!session) {
          that.ensureCashOpen("Debe abrir caja antes de registrar devoluciones.");
          return;
        }
        Promise.all([
          that.api("/documents?type=invoice"),
          that.api("/documents?type=credit_note")
        ]).then(function (res) {
          var invoices = (res[0] || []).filter(function (d) {
            return d.status === "paid" || d.status === "open";
          });
          that.getView().getModel("ret").setProperty("/invoices", invoices);
          that.getView().getModel("ret").setProperty("/creditNotes", res[1] || []);
        }).catch(that.showError.bind(that));
      });
    },

    onInvoiceChange: function (oEvent) {
      var id = oEvent.getSource().getSelectedKey();
      var that = this;
      this.getView().getModel("ret").setProperty("/selectedId", parseInt(id, 10));
      this.api("/documents/" + id).then(function (doc) {
        that.getView().getModel("ret").setProperty("/lines", doc.lines || []);
      }).catch(that.showError.bind(that));
    },

    onCreateCN: function () {
      var that = this;
      var id = this.getView().getModel("ret").getProperty("/selectedId");
      var session = this.getOwnerComponent().getModel("app").getProperty("/cashSession");
      if (!id) {
        this.showError({ message: "Seleccione una factura" });
        return;
      }
      this.api("/credit-notes", {
        method: "POST",
        body: JSON.stringify({
          baseDocId: id,
          cashSessionId: session ? session.id : null,
          remarks: "Devolución POS",
          lines: []
        })
      }).then(function (doc) {
        that.toast("Nota de crédito " + doc.docNumber);
        that.getOwnerComponent().getRouter().navTo("ticket", { id: String(doc.id) });
      }).catch(this.showError.bind(this));
    },

    onPrintTicket: function (oEvent) {
      var ctx = oEvent.getSource().getBindingContext("ret");
      var id = ctx.getProperty("id");
      this.getOwnerComponent().getRouter().navTo("ticket", { id: String(id) });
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
