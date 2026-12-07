sap.ui.define([
  "pos/sap/controller/Base.controller"
], function (Base) {
  "use strict";

  var METHOD = {
    cash: "EFECTIVO",
    card: "TARJETA",
    transfer: "TRANSFERENCIA",
    mixed: "MIXTO",
    other: "OTRO"
  };

  return Base.extend("pos.sap.controller.Ticket", {
    onInit: function () {
      this.getOwnerComponent().getRouter().getRoute("ticket").attachPatternMatched(this._onMatched, this);
    },

    _onMatched: function (oEvent) {
      if (!this.ensureAuth()) return;
      // Forzar recarga limpia del ticket (evitar HTML viejo)
      var box = this.byId("ticketHtml");
      if (box) {
        box.setContent("<div class='ticketPaper ticket80'><div class='center muted'>Cargando DocNum SAP…</div></div>");
      }
      this._docId = String(oEvent.getParameter("arguments").id || "");
      this._pollCount = 0;
      this._loadTicket(true);
    },

    _loadTicket: function (allowPoll) {
      var that = this;
      var id = this._docId;
      // cache-bust
      this.api("/documents/" + id + "/ticket?_=" + Date.now()).then(function (t) {
        if (!that.byId("ticketHtml") || String(that._docId) !== String(id)) return;
        that._render(t);
        var d = t.document || {};
        var synced = !!(d.sapDocNum || d.sapDocEntry);
        var failed = d.sapSyncStatus === "error";
        if (allowPoll && !synced && !failed && that._pollCount < 5) {
          that._pollCount += 1;
          setTimeout(function () {
            if (String(that._docId) === String(id)) {
              that._loadTicket(true);
            }
          }, 500);
        }
      }).catch(that.showError.bind(that));
    },

    _esc: function (s) {
      return String(s == null ? "" : s)
        .replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;");
    },

    _money: function (v) {
      return this.fmtAmount(v);
    },

    _friendlySyncError: function (raw) {
      var s = String(raw || "");
      var low = s.toLowerCase();
      if (low.indexOf("serie") >= 0 || low.indexOf("lote") >= 0 || low.indexOf("serial") >= 0 || low.indexOf("batch") >= 0) {
        return "Hay un artículo con serie/lote (ej. B10000). El POS no los vende. Quite ese producto, sincronice el catálogo y cobre de nuevo.";
      }
      return s || "No se pudo obtener DocNum en SAP.";
    },

    onResync: function () {
      var that = this;
      var id = this._docId;
      if (!id) return;
      var btn = this.byId("btnResync");
      if (btn) btn.setBusy(true);
      this.toast("Reenviando a SAP B1…");
      this.api("/documents/" + id + "/resync", { method: "POST", body: "{}" })
        .then(function (res) {
          if (btn) btn.setBusy(false);
          that.toast(res.message || "Listo");
          that._loadTicket(true);
        })
        .catch(function (e) {
          if (btn) btn.setBusy(false);
          that.showError(e);
        });
    },

    _render: function (t) {
      var d = t.document;
      var isCN = d.docType === "credit_note";
      var title = isCN ? "NOTA DE CREDITO" : "FACTURA DE DEUDOR";
      var subtitle = isCN ? "DEVOLUCION / CREDIT MEMO" : "A/R INVOICE · SAP B1";
      var that = this;

      // DocNum REAL de SAP (no el correlativo local FV-)
      var realDocNum = d.sapDocNum != null && d.sapDocNum !== "" ? String(d.sapDocNum) : "";
      var realEntry = d.sapDocEntry != null && d.sapDocEntry !== "" ? String(d.sapDocEntry) : "";
      var syncFailed = d.sapSyncStatus === "error" && !realDocNum;
      var btn = this.byId("btnResync");
      // Solo mostrar reenvío si falta DocNum (evitar reintentos confusos)
      if (btn) btn.setVisible(!!syncFailed);

      var lines = (d.lines || []).map(function (l) {
        return "" +
          "<tr><td class='item-name' colspan='3'>" + that._esc(l.description) + "</td></tr>" +
          "<tr class='item-row'>" +
          "<td>" + that._esc(l.sku || "") + "</td>" +
          "<td class='right'>" + l.quantity + " x " + that._money(l.unitPrice) + "</td>" +
          "<td class='right'>" + that._money(l.lineTotal) + "</td>" +
          "</tr>";
      }).join("");

      var pay = "";
      if (t.payment) {
        var mixedRows = "";
        if (t.payment.paymentMethod === "mixed" && t.payment.reference) {
          var cashPart = 0, cardPart = 0;
          String(t.payment.reference).split("|").forEach(function (part) {
            part = String(part || "").trim();
            if (part.toLowerCase().indexOf("cash:") === 0) {
              cashPart = parseFloat(part.slice(5)) || 0;
            } else if (part.toLowerCase().indexOf("card:") === 0) {
              cardPart = parseFloat(part.slice(5)) || 0;
            }
          });
          if (cashPart > 0) {
            mixedRows += "<div class='row'><span>Efectivo</span><span>CLP " + that._money(cashPart) + "</span></div>";
          }
          if (cardPart > 0) {
            mixedRows += "<div class='row'><span>Tarjeta</span><span>CLP " + that._money(cardPart) + "</span></div>";
          }
        }
        pay = "" +
          "<div class='line'></div>" +
          "<div class='row'><span>Pago POS</span><span>" + that._esc(t.payment.paymentNumber) + "</span></div>" +
          (t.payment.sapDocNum
            ? "<div class='row'><span>Pago DocNum SAP</span><span>" + that._esc(t.payment.sapDocNum) + "</span></div>"
            : "") +
          "<div class='row'><span>Método</span><span>" + (METHOD[t.payment.paymentMethod] || t.payment.paymentMethod) + "</span></div>" +
          mixedRows +
          "<div class='row'><span>Recibido</span><span>CLP " + that._money(t.payment.receivedAmount) + "</span></div>" +
          "<div class='row'><span>Vuelto</span><span>CLP " + that._money(t.payment.changeAmount) + "</span></div>";
      }

      var docHeader = "";
      if (realDocNum) {
        docHeader =
          "<div class='center muted'>DocNum SAP</div>" +
          "<div class='center bold docnum sap-docnum'>" + that._esc(realDocNum) + "</div>" +
          (realEntry ? "<div class='row'><span>DocEntry</span><span>" + that._esc(realEntry) + "</span></div>" : "") +
          "<div class='row'><span>Ref. POS</span><span>" + that._esc(d.docNumber) + "</span></div>";
      } else if (syncFailed) {
        docHeader =
          "<div class='center bold' style='color:#bb0000'>Sin DocNum SAP</div>" +
          "<div class='center' style='color:#bb0000;font-size:11px;padding:4px 8px'>" +
          that._esc(that._friendlySyncError(d.sapSyncError)) +
          "</div>" +
          "<div class='center muted' style='font-size:10px'>Use «Reenviar a SAP» arriba si ya corrigió el catálogo</div>" +
          "<div class='row'><span>Ref. POS</span><span>" + that._esc(d.docNumber) + "</span></div>";
      } else {
        docHeader =
          "<div class='center muted'>Obteniendo DocNum SAP…</div>" +
          "<div class='row'><span>Ref. POS</span><span>" + that._esc(d.docNumber) + "</span></div>";
      }

      var code = realDocNum || d.docNumber;

      var html = "" +
        "<div class='ticketPaper ticket80' id='printableTicket'>" +
        "<div class='ticket-cut'></div>" +
        "<div class='center brand'>" + that._esc(t.store.name || "Tienda") + "</div>" +
        "<div class='center muted'>" + that._esc(t.store.address || "") + "</div>" +
        "<div class='center'>RUC " + that._esc(t.store.taxId || "") + "</div>" +
        "<div class='center muted'>" + that._esc(t.store.phone || "") + "</div>" +
        "<div class='line'></div>" +
        "<div class='center bold title'>" + title + "</div>" +
        "<div class='center muted'>" + subtitle + "</div>" +
        docHeader +
        "<div class='row'><span>Fecha</span><span>" + new Date(d.docDate).toLocaleString() + "</span></div>" +
        "<div class='row'><span>Cajero</span><span>" + that._esc(t.cashier || "") + "</span></div>" +
        "<div class='row'><span>Cliente</span><span>" + that._esc(d.customerName) + "</span></div>" +
        "<div class='row'><span>Doc. Id.</span><span>" + that._esc(d.customerTaxId || "-") + "</span></div>" +
        (d.baseDocNumber ? "<div class='row'><span>Ref. factura</span><span>" + that._esc(d.baseDocNumber) + "</span></div>" : "") +
        "<div class='line'></div>" +
        "<table class='items'>" + lines + "</table>" +
        "<div class='line'></div>" +
        "<div class='row'><span>Subtotal</span><span>" + that._money(d.subtotal) + "</span></div>" +
        "<div class='row'><span>IVA</span><span>" + that._money(d.taxAmount) + "</span></div>" +
        (Number(d.discountAmount) > 0 ? "<div class='row'><span>Descuento</span><span>-" + that._money(d.discountAmount) + "</span></div>" : "") +
        "<div class='row total'><span>TOTAL</span><span>CLP " + that._money(d.total) + "</span></div>" +
        pay +
        "<div class='line'></div>" +
        "<div class='barcode'>*" + that._esc(code) + "*</div>" +
        "<div class='center muted'>*" + that._esc(code) + "*</div>" +
        "<div class='line'></div>" +
        "<div class='center'>¡Gracias por su compra!</div>" +
        "<div class='center muted'>POS SAP Business One</div>" +
        "<div class='center muted'>" + new Date(t.printedAt || Date.now()).toLocaleString() + "</div>" +
        "<div class='ticket-cut bottom'></div>" +
        "</div>";

      this.byId("ticketHtml").setContent(html);
    },

    onPrint: function () {
      window.print();
    },

    onNavBack: function () {
      this.getOwnerComponent().getRouter().navTo("pos");
    }
  });
});
