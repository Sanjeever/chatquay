#pragma once
#include <QFont>
#include <QImage>

QImage drawMermaidDiagram(const QString &source, const QFont &font, bool dark, qreal dpr, qsizetype pixelBudget);
