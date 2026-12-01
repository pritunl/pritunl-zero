/// <reference path="../References.d.ts"/>
import * as React from 'react';
import * as Blueprint from '@blueprintjs/core';
import * as Constants from '../Constants';
import * as MiscUtils from '../utils/MiscUtils';

interface Props {
	style?: React.CSSProperties;
	grouped?: boolean;
	className?: string;
	dialogClassName?: string;
	hidden?: boolean;
	progressClassName?: string;
	label?: string;
	dialogLabel?: string;
	confirmMsg?: string;
	confirmInput?: boolean;
	items?: string[];
	menuItem?: boolean;
	disabled?: boolean;
	safe?: boolean;
	children?: React.ReactNode
	onConfirm?: () => void;
}

interface State {
	input: string;
	dialog: boolean;
	confirm: number;
	confirming: string;
	force: boolean;
}

const css = {
	box: {
		display: 'inline-flex',
		verticalAlign: 'middle',
	} as React.CSSProperties,
	actionProgress: {
		position: 'absolute',
		bottom: 0,
		left: 0,
		borderRadius: 0,
		borderBottomLeftRadius: '3px',
		borderBottomRightRadius: '3px',
		width: '100%',
		height: '4px',
	} as React.CSSProperties,
	squareActionProgress: {
		position: 'absolute',
		bottom: 0,
		left: 0,
		borderRadius: 0,
		borderBottomLeftRadius: '1px',
		borderBottomRightRadius: '3px',
		width: '100%',
		height: '4px',
	} as React.CSSProperties,
	dialog: {
		scrollbarGutter: "stable",
		width: '340px',
		position: 'absolute',
	} as React.CSSProperties,
	label: {
		width: '100%',
		maxWidth: '220px',
		margin: '18px 0 0 0',
	} as React.CSSProperties,
	input: {
		width: '100%',
	} as React.CSSProperties,
	items: {
		maxHeight: "350px",
		overflowY: "auto",
	} as React.CSSProperties,
};

export default class ConfirmButton extends React.Component<Props, State> {
	constructor(props: Props, context: any) {
		super(props, context);
		this.state = {
			input: '',
			dialog: false,
			confirm: 0,
			confirming: null,
			force: false,
		};
	}

	openDialog = (evt?: React.MouseEvent<HTMLElement>): void => {
		this.setState({
			...this.state,
			dialog: true,
			force: evt?.ctrlKey || false,
		});
	}

	closeDialog = (): void => {
		this.setState({
			...this.state,
			dialog: false,
			input: '',
			force: false,
		});
	}

	closeDialogConfirm = (): void => {
		if (!this.state.dialog) {
			return;
		}

		this.setState({
			...this.state,
			dialog: false,
			input: '',
		});
		if (this.props.onConfirm) {
			this.props.onConfirm();
		}
	}

	confirm = (evt: React.MouseEvent<{}>): void => {
		let confirmId = MiscUtils.uuid();

		if (evt.shiftKey) {
			if (this.props.onConfirm) {
				this.props.onConfirm();
			}
			return;
		}

		this.setState({
			...this.state,
			confirming: confirmId,
		});

		let i = 10;
		let id = setInterval(() => {
			if (i > 100) {
				clearInterval(id);
				setTimeout(() => {
					if (this.state.confirming === confirmId) {
						this.setState({
							...this.state,
							confirm: 0,
							confirming: null,
						});
						if (this.props.onConfirm) {
							this.props.onConfirm();
						}
					}
				}, 250);
				return;
			} else if (!this.state.confirming) {
				clearInterval(id);
				this.setState({
					...this.state,
					confirm: 0,
					confirming: null,
				});
				return;
			}

			if (i % 10 === 0) {
				this.setState({
					...this.state,
					confirm: i / 10,
				});
			}

			i += 2;
		}, 8);
	}

	clearConfirm = (): void => {
		this.setState({
			...this.state,
			confirm: 0,
			confirming: null,
		});
	}

	render(): JSX.Element {
		let dialog = Constants.mobile || this.props.safe || this.props.menuItem;

		let style = {
			...this.props.style,
		};
		style.position = 'relative';

		let className = this.props.className || '';
		if (!this.props.label) {
			className += ' bp5-button-empty';
		}
		if (this.props.disabled) {
			className += ' bp5-disabled';
		}

		let dialogClassName = this.props.dialogClassName ||
			this.props.className || '';
		if (!this.props.label && !this.props.dialogLabel) {
			dialogClassName += ' bp5-button-empty';
		}

		let confirmInput: JSX.Element;
		if (this.props.confirmInput && !this.state.force) {
			confirmInput = <label
				className="bp5-label"
				style={css.label}
			>
				Enter "delete" to confirm:
				<input
					className="bp5-input"
					style={css.input}
					disabled={this.props.disabled}
					autoCapitalize="off"
					spellCheck={false}
					placeholder='Enter "delete" to confirm'
					value={this.state.input}
					onKeyDown={(evt): void => {
						if (evt.key === "Enter" && this.state.input === 'delete') {
							this.closeDialogConfirm();
						}
					}}
					onChange={(evt): void => {
						this.setState({
							...this.state,
							input: evt.target.value,
						});
					}}
				/>
			</label>;
		}

		if (dialog) {
			let confirmMsg = this.props.confirmMsg ? this.props.confirmMsg :
				'Confirm ' + (this.props.label || '');
			let itemsList: JSX.Element;
			if (this.props.items) {
				let items: JSX.Element[] = [];
				for (let item of this.props.items) {
					items.push(<li key={item}>{item}</li>);
				}
				itemsList = <ul style={css.items}>{items}</ul>;
			}

			let dialogElem = <Blueprint.Dialog
				title="Confirm"
				style={css.dialog}
				isOpen={this.state.dialog}
				usePortal={true}
				portalContainer={document.body}
				onClose={this.closeDialog}
			>
				<div className="bp5-dialog-body">
					{confirmMsg}
					{itemsList}
					{confirmInput}
				</div>
				<div className="bp5-dialog-footer">
					<div className="bp5-dialog-footer-actions">
						<button
							className="bp5-button"
							type="button"
							onClick={this.closeDialog}
						>Cancel</button>
						<button
							className={'bp5-button ' + dialogClassName}
							type="button"
							disabled={this.props.confirmInput && !this.state.force &&
								this.state.input !== 'delete'}
							onClick={this.closeDialogConfirm}
						>{this.props.dialogLabel || this.props.label}</button>
					</div>
				</div>
			</Blueprint.Dialog>

			if (this.props.menuItem) {
				return <div>
					<Blueprint.MenuItem
						key="menu-new-unit"
						className={className}
						disabled={this.props.disabled}
						hidden={this.props.hidden}
						onClick={(evt): void => {
							evt.preventDefault()
							evt.stopPropagation()
							this.openDialog(evt as React.MouseEvent<HTMLElement>)
						}}
						text={this.props.label}
					>{this.props.children}</Blueprint.MenuItem>
					{dialogElem}
				</div>
			}

			return <div style={css.box}>
				<button
					className={'bp5-button ' + className}
					style={style}
					type="button"
					hidden={this.props.hidden}
					disabled={this.props.disabled}
					onMouseDown={dialog ? undefined : this.confirm}
					onMouseUp={dialog ? undefined : this.clearConfirm}
					onMouseLeave={dialog ? undefined : this.clearConfirm}
					onClick={dialog ? (evt) => this.openDialog(evt) : undefined}
				>
					{this.props.children || this.props.label}
				</button>
				{dialogElem}
			</div>
		} else {
			let confirmElem: JSX.Element;

			if (this.state.confirming) {
				let confirmStyle = {
					width: this.state.confirm * 10 + '%',
					backgroundColor: style.color,
					borderRadius: 0,
					left: 0,
				};

				let progressStyle: React.CSSProperties;
				if (this.props.grouped) {
					progressStyle = css.squareActionProgress;
				} else {
					progressStyle = css.actionProgress;
				}

				confirmElem = <div
					className={'bp5-progress-bar bp5-no-stripes ' + (
						this.props.progressClassName || '')}
					style={progressStyle}
				>
					<div className="bp5-progress-meter" style={confirmStyle}/>
				</div>;
			}

			return <button
				className={'bp5-button ' + className}
				style={style}
				type="button"
				hidden={this.props.hidden}
				disabled={this.props.disabled}
				onMouseDown={dialog ? undefined : this.confirm}
				onMouseUp={dialog ? undefined : this.clearConfirm}
				onMouseLeave={dialog ? undefined : this.clearConfirm}
				onClick={dialog ? this.openDialog : undefined}
			>
				{this.props.children || this.props.label}
				{confirmElem}
			</button>;
		}
	}
}
