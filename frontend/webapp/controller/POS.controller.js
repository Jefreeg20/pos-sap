sap.ui.define([
  "pos/sap/controller/Base.controller",
  "sap/ui/model/json/JSONModel",
  "sap/ui/Device",
  "sap/m/Dialog",
  "sap/m/List",
  "sap/m/StandardListItem",
  "sap/m/SearchField",
  "sap/m/Button",
  "sap/m/Text",
  "sap/m/Title",
  "sap/m/Label",
  "sap/m/Input",
  "sap/m/VBox",
  "sap/m/HBox",
  "sap/m/SegmentedButton",
  "sap/m/SegmentedButtonItem",
  "sap/ui/core/HTML"
], function (
  Base, JSONModel, Device, Dialog, List, StandardListItem, SearchField, Button, Text, Title,
  Label, Input, VBox, HBox, SegmentedButton, SegmentedButtonItem, HTML
) {
  "use strict";

  return Base.extend("pos.sap.controller.POS", {
    onInit: function () {
      this.getView().setModel(new JSONModel({
        products: [],
        cart: [],
        customer: null,
        baseSap: null,
        subtotal: 0, tax: 0, total: 0, received: ""
      }), "pos");
      this.getOwnerComponent().getRouter().getRoute("pos").attachPatternMatched(this._onMatched, this);
    },

    _onMatched: function () {
      if (!this.ensureAuth()) return;
      var that = this;
      this.refreshCashSession().then(function (session) {
        if (!session) {
          that.ensureCashOpen("Debe abrir caja antes de usar el punto de venta.");
          return;
        }
        that._connectLiveThenLoad();
        that._setPosMode(Device.resize.width < 900 ? "catalog" : "both");
      });
    },

    // Conexión en vivo a SAP + sync catálogo al entrar al POS
    _connectLiveThenLoad: function () {
      var that = this;
      this.api("/b1/live").then(function (live) {
        var app = that.getOwnerComponent().getModel("app");
        var connected = !!live.connected;
        app.setProperty("/b1Live", {
          enabled: live.enabled !== false,
          connected: connected,
          label: connected ? ("SAP online · " + (live.latencyMs || 0) + " ms") : "SAP offline",
          state: connected ? "Success" : "Error",
          latencyMs: live.latencyMs || 0,
          companyDB: live.companyDB || "",
          message: live.message || ""
        });
        if (!connected && live.enabled !== false) {
          that.toast("SAP B1 sin conexión en vivo");
        }
        if (connected) {
          return that.api("/b1/sync", { method: "POST", body: JSON.stringify({ scope: "all" }) });
        }
      }).catch(function () {
        that.toast("No se pudo verificar SAP B1");
      }).then(function () {
        that._loadDefaultCustomer();
        that.loadProducts("");
      });
    },

    // Preferir clientes CLP / multi-moneda (##) — la caja B1 es CLP, no EUR
    _loadDefaultCustomer: function () {
      var that = this;
      var preferred = ["C20000", "C000001", "C23900", "C26000", "C30000"];
      this.api("/customers").then(function (rows) {
        if (!rows || !rows.length) return;
        var found = null;
        preferred.some(function (code) {
          found = rows.find(function (c) { return c.cardCode === code; });
          return !!found;
        });
        if (!found) {
          found = rows.find(function (c) { return c.cardCode && c.cardCode.indexOf("C5") !== 0; }) || rows[0];
        }
        that.getView().getModel("pos").setProperty("/customer", {
          id: found.id, cardCode: found.cardCode, cardName: found.cardName
        });
      }).catch(function () { /* silencioso */ });
    },

    onPosModeChange: function (oEvent) {
      var key = oEvent.getSource().getSelectedKey();
      this._setPosMode(key);
    },

    _setPosMode: function (mode) {
      var layout = this.byId("posLayout");
      var tabs = this.byId("posMode");
      if (!layout) return;
      layout.removeStyleClass("mode-catalog");
      layout.removeStyleClass("mode-cart");
      if (mode === "both" || Device.resize.width >= 900) {
        if (tabs) tabs.setSelectedKey("catalog");
        return;
      }
      layout.addStyleClass(mode === "cart" ? "mode-cart" : "mode-catalog");
      if (tabs) tabs.setSelectedKey(mode === "cart" ? "cart" : "catalog");
    },

    loadProducts: function (q) {
      var that = this;
      var wh = this.getOwnerComponent().getModel("app").getProperty("/warehouseId") || 1;
      this.api("/products?warehouseId=" + wh + "&q=" + encodeURIComponent(q || "")).then(function (list) {
        that.getView().getModel("pos").setProperty("/products", list);
        that._renderProducts(list);
      }).catch(that.showError.bind(that));
    },

    _renderProducts: function (list) {
      var box = this.byId("productBox");
      box.destroyItems();
      var that = this;
      (list || []).forEach(function (p) {
        var html = new HTML({
          content: "<div class='productCard' data-id='" + p.id + "'>" +
            "<div class='sku'>" + p.sku + "</div>" +
            "<div class='name'>" + p.name + "</div>" +
            "<div class='price'>" + that.fmtMoney(p.unitPrice) + "</div>" +
            "<div class='stock'>Stock: " + p.stock + "</div></div>"
        });
        html.attachBrowserEvent("click", function () {
          that.addProduct(p);
        });
        box.addItem(html);
      });
    },

    onSearchProduct: function (oEvent) {
      var q = oEvent.getParameter("newValue") || oEvent.getParameter("query") || "";
      this.loadProducts(q);
    },

    addProduct: function (p) {
      var m = this.getView().getModel("pos");
      var cart = m.getProperty("/cart") || [];
      var found = cart.find(function (l) { return l.productId === p.id; });
      if (found) {
        found.quantity += 1;
      } else {
        cart.push({
          productId: p.id,
          description: p.name,
          quantity: 1,
          unitPrice: p.unitPrice,
          taxRate: p.taxRate,
          discountPct: 0,
          lineTotal: 0
        });
      }
      m.setProperty("/cart", cart);
      this._recalc();
      this.toast(p.name + " agregado");
      if (Device.resize.width < 900) {
        this._setPosMode("cart");
      }
    },

    onQtyChange: function () {
      this._recalc();
    },

    _cartIndexFromEvent: function (oEvent) {
      var ctx = oEvent.getSource().getBindingContext("pos");
      return parseInt(ctx.getPath().split("/").pop(), 10);
    },

    onQtyMinus: function (oEvent) {
      var m = this.getView().getModel("pos");
      var cart = m.getProperty("/cart") || [];
      var idx = this._cartIndexFromEvent(oEvent);
      if (!cart[idx]) return;
      if (cart[idx].quantity <= 1) {
        cart.splice(idx, 1);
      } else {
        cart[idx].quantity -= 1;
      }
      m.setProperty("/cart", cart);
      this._recalc();
    },

    onQtyPlus: function (oEvent) {
      var m = this.getView().getModel("pos");
      var cart = m.getProperty("/cart") || [];
      var idx = this._cartIndexFromEvent(oEvent);
      if (!cart[idx]) return;
      cart[idx].quantity += 1;
      m.setProperty("/cart", cart);
      this._recalc();
    },

    onRemoveLine: function (oEvent) {
      var idx = this._cartIndexFromEvent(oEvent);
      var m = this.getView().getModel("pos");
      var cart = m.getProperty("/cart");
      cart.splice(idx, 1);
      m.setProperty("/cart", cart);
      this._recalc();
    },

    onClearCart: function () {
      var m = this.getView().getModel("pos");
      m.setProperty("/cart", []);
      m.setProperty("/received", "");
      m.setProperty("/baseSap", null);
      this._recalc();
    },

    onOpenSalesDoc: function () {
      var that = this;
      if (!this.ensureCashOpen("Debe abrir caja para facturar un pedido/cotización.")) return;

      var model = new JSONModel({
        docType: "order",
        status: "open",
        query: "",
        busy: false,
        items: []
      });
      var cache = {};

      var typeBtn = new SegmentedButton({
        selectedKey: "order",
        width: "100%",
        selectionChange: function (e) {
          model.setProperty("/docType", e.getSource().getSelectedKey());
          loadList();
        },
        items: [
          new SegmentedButtonItem({ key: "order", text: "Pedidos", icon: "sap-icon://sales-order" }),
          new SegmentedButtonItem({ key: "quotation", text: "Cotizaciones", icon: "sap-icon://request" })
        ]
      });

      var statusBtn = new SegmentedButton({
        selectedKey: "open",
        width: "100%",
        selectionChange: function (e) {
          model.setProperty("/status", e.getSource().getSelectedKey());
          loadList();
        },
        items: [
          new SegmentedButtonItem({ key: "open", text: "Abiertos" }),
          new SegmentedButtonItem({ key: "closed", text: "Cerrados" }),
          new SegmentedButtonItem({ key: "all", text: "Todos" })
        ]
      }).addStyleClass("sapUiTinyMarginTop");

      var list = new List({
        mode: "SingleSelectMaster",
        noDataText: "Sin documentos",
        items: {
          path: "/items",
          template: new StandardListItem({
            title: "{title}",
            description: "{description}",
            info: "{statusLabel}",
            infoState: "{infoState}",
            type: "Active"
          })
        }
      });
      list.setModel(model);

      var search = new SearchField({
        placeholder: "DocNum, cliente o código…",
        liveChange: function (e) {
          model.setProperty("/query", e.getParameter("newValue") || "");
          loadList();
        },
        search: function () { loadList(); }
      });

      var loadList = function () {
        model.setProperty("/busy", true);
        var t = model.getProperty("/docType");
        var q = model.getProperty("/query") || "";
        var st = model.getProperty("/status") || "open";
        that.api("/b1/sales-docs?type=" + encodeURIComponent(t) +
          "&status=" + encodeURIComponent(st) +
          "&q=" + encodeURIComponent(q))
          .then(function (rows) {
            cache = {};
            var items = (rows || []).map(function (d) {
              cache[String(d.docEntry)] = d;
              var open = d.status === "bost_Open";
              return {
                title: (t === "quotation" ? "Cotiz. #" : "Pedido #") + d.docNum + " · " + (d.cardName || ""),
                description: d.cardCode + " · " + that.fmtMoney(d.docTotal),
                statusLabel: open ? "Abierto" : "Cerrado",
                infoState: open ? "Success" : "Warning",
                info: String(d.docEntry),
                docEntry: d.docEntry
              };
            });
            model.setProperty("/items", items);
            model.setProperty("/busy", false);
          })
          .catch(function (err) {
            model.setProperty("/busy", false);
            that.showError(err);
          });
      };

      var dlg = new Dialog({
        title: "Pedido / Cotización SAP B1",
        contentWidth: "480px",
        stretch: Device.system.phone,
        busy: "{/busy}",
        busyIndicatorDelay: 0,
        content: [
          new VBox({
            width: "100%",
            items: [
              new Text({ text: "La factura se liga en el Mapa de relaciones. Solo se pueden traer líneas con cantidad abierta." }),
              typeBtn,
              statusBtn,
              search,
              list
            ]
          }).addStyleClass("sapUiTinyMargin")
        ],
        beginButton: new Button({
          text: "Traer al carrito",
          type: "Emphasized",
          icon: "sap-icon://cart-3",
          press: function () {
            var item = list.getSelectedItem();
            if (!item) {
              that.showError({ message: "Seleccione un documento" });
              return;
            }
            var ctx = item.getBindingContext();
            var entry = ctx ? String(ctx.getProperty("docEntry") || "") : "";
            if (!entry) {
              // fallback: info ya no guarda entry; leer del título vía cache keys
              that.showError({ message: "No se pudo leer el documento" });
              return;
            }
            var summary = cache[entry];
            if (summary && summary.status && summary.status !== "bost_Open") {
              that.showError({ message: "El documento está cerrado en SAP. Elija uno Abierto (o con cantidad pendiente)." });
              return;
            }
            var docType = model.getProperty("/docType");
            dlg.setBusy(true);
            that.api("/b1/sales-docs/" + docType + "/" + entry)
              .then(function (detail) {
                dlg.setBusy(false);
                that._applySalesDoc(detail);
                dlg.close();
                that.toast((docType === "quotation" ? "Cotización" : "Pedido") +
                  " #" + (detail.docNum || (summary && summary.docNum) || entry) + " cargado");
                if (Device.resize.width < 900) {
                  that._setPosMode("cart");
                }
              })
              .catch(function (err) {
                dlg.setBusy(false);
                that.showError(err);
              });
          }
        }),
        endButton: new Button({ text: "Cancelar", press: function () { dlg.close(); } }),
        afterClose: function () { dlg.destroy(); }
      });
      dlg.setModel(model);
      dlg.open();
      loadList();
    },

    _applySalesDoc: function (detail) {
      var m = this.getView().getModel("pos");
      if (detail.customer) {
        m.setProperty("/customer", {
          id: detail.customer.id,
          cardCode: detail.customer.cardCode,
          cardName: detail.customer.cardName
        });
      }
      var cart = [];
      var skipped = 0;
      (detail.lines || []).forEach(function (l) {
        if (!l.productId) {
          skipped += 1;
          return;
        }
        cart.push({
          productId: l.productId,
          description: l.description || l.itemCode,
          quantity: l.openQty || l.quantity || 1,
          unitPrice: l.unitPrice,
          taxRate: l.taxRate || 19,
          discountPct: l.discountPct || 0,
          lineTotal: 0,
          sapBaseLine: l.lineNum
        });
      });
      if (!cart.length) {
        this.showError({ message: "No hay líneas facturables en el POS" });
        return;
      }
      m.setProperty("/cart", cart);
      m.setProperty("/baseSap", {
        docType: detail.docType,
        docEntry: detail.docEntry,
        docNum: detail.docNum,
        baseType: detail.baseType
      });
      this._recalc();
      if (skipped > 0) {
        this.toast(skipped + " línea(s) omitidas (no disponibles en POS)");
      }
    },

    _recalc: function () {
      var m = this.getView().getModel("pos");
      var cart = m.getProperty("/cart") || [];
      var sub = 0, tax = 0, tot = 0;
      cart.forEach(function (l) {
        var gross = l.quantity * l.unitPrice;
        var disc = gross * ((l.discountPct || 0) / 100);
        var base = gross - disc;
        var t = base * ((l.taxRate || 0) / 100);
        l.lineTotal = Math.round((base + t) * 100) / 100;
        sub += base;
        tax += t;
        tot += l.lineTotal;
      });
      m.setProperty("/cart", cart);
      m.setProperty("/subtotal", Math.round(sub * 100) / 100);
      m.setProperty("/tax", Math.round(tax * 100) / 100);
      m.setProperty("/total", Math.round(tot * 100) / 100);
      m.setProperty("/received", "");
    },

    onSelectCustomer: function () {
      var that = this;
      var cache = {};
      var list = new List({ mode: "SingleSelectMaster" });
      var search = new SearchField({
        liveChange: function (e) {
          that.api("/customers?q=" + encodeURIComponent(e.getParameter("newValue") || "")).then(function (rows) {
            list.destroyItems();
            rows.forEach(function (c) {
              cache[c.id] = c;
              list.addItem(new StandardListItem({
                title: c.cardName,
                description: c.cardCode + " · " + (c.taxId || ""),
                type: "Active",
                info: String(c.id)
              }));
            });
          });
        }
      });
      var dlg = new Dialog({
        title: "Seleccionar cliente (Business Partner)",
        contentWidth: "420px",
        content: [search, list],
        beginButton: new Button({
          text: "Elegir", type: "Emphasized",
          press: function () {
            var item = list.getSelectedItem();
            if (item) {
              that.getView().getModel("pos").setProperty("/customer", cache[item.getInfo()]);
            }
            dlg.close();
          }
        }),
        endButton: new Button({ text: "Cancelar", press: function () { dlg.close(); } }),
        afterClose: function () { dlg.destroy(); }
      });
      search.fireLiveChange({ newValue: "" });
      dlg.open();
    },

    onCheckout: function () {
      var m = this.getView().getModel("pos");
      var app = this.getOwnerComponent().getModel("app");
      var cart = m.getProperty("/cart") || [];
      var customer = m.getProperty("/customer");
      var session = app.getProperty("/cashSession");

      if (!session) {
        this.showError({ message: "Debe abrir caja antes de vender" });
        return;
      }
      if (!cart.length) {
        this.showError({ message: "El carrito está vacío" });
        return;
      }
      if (!customer || !customer.id) {
        this.showError({ message: "Seleccione un cliente" });
        return;
      }

      var b1 = app.getProperty("/b1Live") || {};
      if (b1.enabled !== false && !b1.connected) {
        this.showError({ message: "SAP B1 está offline. Espere la reconexión en vivo o revise Integración B1." });
        return;
      }

      this._openPayDialog(m.getProperty("/total"), customer, cart, session, app);
    },

    _round2: function (n) {
      return Math.round(Number(n || 0) * 100) / 100;
    },

    _openPayDialog: function (total, customer, cart, session, app) {
      var that = this;
      var tot = this._round2(total);
      var payModel = new JSONModel({
        method: "cash",
        total: tot,
        received: tot.toFixed(2),
        change: "0.00",
        cashPart: tot.toFixed(2),
        cardPart: "0.00",
        reference: "",
        showCash: true,
        showCard: false,
        showMixed: false,
        busy: false
      });

      var syncChange = function () {
        var method = payModel.getProperty("/method");
        var received = parseFloat(payModel.getProperty("/received"));
        if (method === "cash" && !isNaN(received)) {
          payModel.setProperty("/change", that._round2(Math.max(0, received - tot)).toFixed(2));
        } else {
          payModel.setProperty("/change", "0.00");
        }
      };

      var applyMethod = function (key) {
        payModel.setProperty("/method", key);
        payModel.setProperty("/showCash", key === "cash");
        payModel.setProperty("/showCard", key === "card");
        payModel.setProperty("/showMixed", key === "mixed");
        if (key === "cash") {
          payModel.setProperty("/received", tot.toFixed(2));
        } else if (key === "mixed") {
          payModel.setProperty("/cashPart", tot.toFixed(2));
          payModel.setProperty("/cardPart", "0.00");
        } else {
          payModel.setProperty("/reference", "");
        }
        syncChange();
      };

      var methodBtn = new SegmentedButton({
        selectedKey: "cash",
        width: "100%",
        selectionChange: function (e) {
          applyMethod(e.getSource().getSelectedKey());
        },
        items: [
          new SegmentedButtonItem({ key: "cash", text: "Efectivo", icon: "sap-icon://money-bills" }),
          new SegmentedButtonItem({ key: "card", text: "Tarjeta", icon: "sap-icon://credit-card" }),
          new SegmentedButtonItem({ key: "mixed", text: "Mixto", icon: "sap-icon://finance" })
        ]
      });

      var totalRow = new HBox({
        justifyContent: "SpaceBetween",
        alignItems: "Center",
        items: [
          new Label({ text: "Total a cobrar", design: "Bold" }),
          new Title({
            level: "H3",
            text: {
              path: "pay>/total",
              formatter: function (v) { return that.fmtMoney(v); }
            }
          }).addStyleClass("b1Total")
        ]
      }).addStyleClass("sapUiSmallMarginBottom");

      var cashBox = new VBox({
        visible: "{pay>/showCash}",
        items: [
          new Label({ text: "Monto recibido" }),
          new Input({
            type: "Number",
            value: "{pay>/received}",
            width: "100%",
            liveChange: function () { syncChange(); },
            change: function () { syncChange(); }
          }),
          new HBox({
            justifyContent: "SpaceBetween",
            items: [
              new Label({ text: "Vueltos" }),
              new Text({
                text: {
                  path: "pay>/change",
                  formatter: function (v) { return that.fmtMoney(v); }
                }
              })
            ]
          }).addStyleClass("sapUiTinyMarginTop")
        ]
      }).addStyleClass("sapUiSmallMarginTop");

      var cardRefLabel = new Label({ text: "Referencia (opcional)" }).addStyleClass("sapUiTinyMarginTop");
      var cardBox = new VBox({
        visible: "{pay>/showCard}",
        items: [
          new Text({ text: "Se cobrará el total con tarjeta." }),
          cardRefLabel,
          new Input({
            value: "{pay>/reference}",
            placeholder: "Últimos 4 dígitos / autorización",
            width: "100%",
            maxLength: 40
          })
        ]
      }).addStyleClass("sapUiSmallMarginTop");

      var mixedCardLabel = new Label({ text: "Tarjeta" }).addStyleClass("sapUiTinyMarginTop");
      var mixedHint = new Text({
        text: "La suma de efectivo + tarjeta debe igualar el total."
      }).addStyleClass("sapUiTinyMarginTop");
      var mixedBox = new VBox({
        visible: "{pay>/showMixed}",
        items: [
          new Label({ text: "Efectivo" }),
          new Input({
            type: "Number",
            value: "{pay>/cashPart}",
            width: "100%",
            liveChange: function (e) {
              var cash = parseFloat(e.getParameter("value"));
              if (isNaN(cash)) cash = 0;
              cash = that._round2(Math.min(Math.max(0, cash), tot));
              payModel.setProperty("/cardPart", that._round2(tot - cash).toFixed(2));
            }
          }),
          mixedCardLabel,
          new Input({
            type: "Number",
            value: "{pay>/cardPart}",
            width: "100%",
            liveChange: function (e) {
              var card = parseFloat(e.getParameter("value"));
              if (isNaN(card)) card = 0;
              card = that._round2(Math.min(Math.max(0, card), tot));
              payModel.setProperty("/cashPart", that._round2(tot - card).toFixed(2));
            }
          }),
          mixedHint
        ]
      }).addStyleClass("sapUiSmallMarginTop");

      var content = new VBox({
        width: "100%",
        items: [totalRow, methodBtn, cashBox, cardBox, mixedBox]
      });

      var confirmBtn = new Button({
        text: "Confirmar cobro",
        type: "Emphasized",
        icon: "sap-icon://accept",
        enabled: "{= !${pay>/busy} }",
        press: function () {
          that._confirmPay(dlg, payModel, tot, customer, cart, session, app);
        }
      });

      var dlg = new Dialog({
        title: "Cobro → SAP B1 en vivo",
        contentWidth: "420px",
        stretch: Device.system.phone,
        content: [content],
        beginButton: confirmBtn,
        endButton: new Button({
          text: "Cancelar",
          enabled: "{= !${pay>/busy} }",
          press: function () { dlg.close(); }
        }),
        afterClose: function () { dlg.destroy(); }
      });
      dlg.setModel(payModel, "pay");
      dlg.open();
    },

    _confirmPay: function (dlg, payModel, tot, customer, cart, session, app) {
      var that = this;
      var method = payModel.getProperty("/method");
      var received = tot;
      var reference = "";

      if (method === "cash") {
        received = parseFloat(payModel.getProperty("/received"));
        if (isNaN(received) || received < tot - 0.001) {
          this.showError({ message: "Monto recibido insuficiente" });
          return;
        }
        received = this._round2(received);
      } else if (method === "card") {
        received = tot;
        reference = (payModel.getProperty("/reference") || "").trim();
      } else if (method === "mixed") {
        var cashPart = parseFloat(payModel.getProperty("/cashPart"));
        var cardPart = parseFloat(payModel.getProperty("/cardPart"));
        if (isNaN(cashPart) || isNaN(cardPart) || cashPart < 0 || cardPart < 0) {
          this.showError({ message: "Indique montos válidos para mixto" });
          return;
        }
        cashPart = this._round2(cashPart);
        cardPart = this._round2(cardPart);
        if (Math.abs(cashPart + cardPart - tot) > 0.01) {
          this.showError({ message: "Efectivo + tarjeta debe igualar el total (" + this.fmtMoney(tot) + ")" });
          return;
        }
        if (cashPart <= 0 || cardPart <= 0) {
          this.showError({ message: "En mixto ambos montos deben ser mayores a cero" });
          return;
        }
        received = tot;
        reference = "cash:" + cashPart.toFixed(2) + "|card:" + cardPart.toFixed(2);
      }

      var baseSap = this.getView().getModel("pos").getProperty("/baseSap");
      var remarks = "Venta POS";
      if (baseSap && baseSap.docNum) {
        remarks = (baseSap.docType === "quotation" ? "Cotización" : "Pedido") +
          " SAP " + baseSap.docNum + " / Venta POS";
      }
      var payload = {
        customerId: customer.id,
        warehouseId: app.getProperty("/warehouseId") || 1,
        cashSessionId: session.id,
        remarks: remarks,
        lines: cart.map(function (l) {
          var row = {
            productId: l.productId,
            description: l.description,
            quantity: l.quantity,
            unitPrice: l.unitPrice,
            taxRate: l.taxRate,
            discountPct: l.discountPct || 0
          };
          if (baseSap && (l.sapBaseLine === 0 || l.sapBaseLine > 0)) {
            row.sapBaseLine = l.sapBaseLine;
          }
          return row;
        }),
        payment: {
          paymentMethod: method,
          receivedAmount: received,
          reference: reference
        }
      };
      if (baseSap && baseSap.docEntry) {
        payload.baseSapType = baseSap.docType;
        payload.baseSapEntry = baseSap.docEntry;
        payload.baseSapNum = baseSap.docNum;
      }

      payModel.setProperty("/busy", true);
      dlg.setBusy(true);
      dlg.setBusyIndicatorDelay(0);
      this.toast("Enviando factura y pago a SAP B1…");
      this.api("/invoices", { method: "POST", body: JSON.stringify(payload) })
        .then(function (res) {
          dlg.setBusy(false);
          dlg.close();
          var doc = res.document || {};
          if (doc.sapDocNum) {
            that.toast("DocNum SAP " + doc.sapDocNum + " · " + doc.docNumber);
          } else if (doc.sapSyncStatus === "error") {
            that.showError({ message: "Cobro local OK, pero SAP falló: " + (doc.sapSyncError || "sin DocNum") });
          } else {
            that.toast("Factura " + doc.docNumber + " cobrada");
          }
          that.onClearCart();
          that.loadProducts("");
          that.getOwnerComponent().getRouter().navTo("ticket", { id: String(doc.id) });
        })
        .catch(function (err) {
          payModel.setProperty("/busy", false);
          dlg.setBusy(false);
          that.showError(err);
        });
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
