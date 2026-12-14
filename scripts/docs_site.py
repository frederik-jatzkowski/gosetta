"""Provide the Pygments stylesheet used by MkDocs code blocks."""

from mkdocs.structure.files import File
from pygments.formatters import HtmlFormatter


def on_files(files, config):
    files.append(
        File.generated(
            config,
            "styles/code.css",
            content=HtmlFormatter().get_style_defs(".codehilite"),
        )
    )
    return files
