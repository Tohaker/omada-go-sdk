# NatTraversalTunnelGridVONatTraversalTunnelVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CurrentPage** | Pointer to **int32** | Current page number. | [optional] 
**CurrentSize** | Pointer to **int32** | Number of entries per page. | [optional] 
**Data** | Pointer to [**[]NatTraversalTunnelVO**](NatTraversalTunnelVO.md) | Items on the current page. | [optional] 
**SupportSshTelnetTunnel** | Pointer to **bool** | Whether to support SSH/Telnet tunnel. true: Supports SSH/Telnet tunnel; false: Does not support SSH/Telnet tunnel. | [optional] 
**TotalRows** | Pointer to **int64** | Total rows of all items. | [optional] 

## Methods

### NewNatTraversalTunnelGridVONatTraversalTunnelVO

`func NewNatTraversalTunnelGridVONatTraversalTunnelVO() *NatTraversalTunnelGridVONatTraversalTunnelVO`

NewNatTraversalTunnelGridVONatTraversalTunnelVO instantiates a new NatTraversalTunnelGridVONatTraversalTunnelVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNatTraversalTunnelGridVONatTraversalTunnelVOWithDefaults

`func NewNatTraversalTunnelGridVONatTraversalTunnelVOWithDefaults() *NatTraversalTunnelGridVONatTraversalTunnelVO`

NewNatTraversalTunnelGridVONatTraversalTunnelVOWithDefaults instantiates a new NatTraversalTunnelGridVONatTraversalTunnelVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCurrentPage

`func (o *NatTraversalTunnelGridVONatTraversalTunnelVO) GetCurrentPage() int32`

GetCurrentPage returns the CurrentPage field if non-nil, zero value otherwise.

### GetCurrentPageOk

`func (o *NatTraversalTunnelGridVONatTraversalTunnelVO) GetCurrentPageOk() (*int32, bool)`

GetCurrentPageOk returns a tuple with the CurrentPage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentPage

`func (o *NatTraversalTunnelGridVONatTraversalTunnelVO) SetCurrentPage(v int32)`

SetCurrentPage sets CurrentPage field to given value.

### HasCurrentPage

`func (o *NatTraversalTunnelGridVONatTraversalTunnelVO) HasCurrentPage() bool`

HasCurrentPage returns a boolean if a field has been set.

### GetCurrentSize

`func (o *NatTraversalTunnelGridVONatTraversalTunnelVO) GetCurrentSize() int32`

GetCurrentSize returns the CurrentSize field if non-nil, zero value otherwise.

### GetCurrentSizeOk

`func (o *NatTraversalTunnelGridVONatTraversalTunnelVO) GetCurrentSizeOk() (*int32, bool)`

GetCurrentSizeOk returns a tuple with the CurrentSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentSize

`func (o *NatTraversalTunnelGridVONatTraversalTunnelVO) SetCurrentSize(v int32)`

SetCurrentSize sets CurrentSize field to given value.

### HasCurrentSize

`func (o *NatTraversalTunnelGridVONatTraversalTunnelVO) HasCurrentSize() bool`

HasCurrentSize returns a boolean if a field has been set.

### GetData

`func (o *NatTraversalTunnelGridVONatTraversalTunnelVO) GetData() []NatTraversalTunnelVO`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *NatTraversalTunnelGridVONatTraversalTunnelVO) GetDataOk() (*[]NatTraversalTunnelVO, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *NatTraversalTunnelGridVONatTraversalTunnelVO) SetData(v []NatTraversalTunnelVO)`

SetData sets Data field to given value.

### HasData

`func (o *NatTraversalTunnelGridVONatTraversalTunnelVO) HasData() bool`

HasData returns a boolean if a field has been set.

### GetSupportSshTelnetTunnel

`func (o *NatTraversalTunnelGridVONatTraversalTunnelVO) GetSupportSshTelnetTunnel() bool`

GetSupportSshTelnetTunnel returns the SupportSshTelnetTunnel field if non-nil, zero value otherwise.

### GetSupportSshTelnetTunnelOk

`func (o *NatTraversalTunnelGridVONatTraversalTunnelVO) GetSupportSshTelnetTunnelOk() (*bool, bool)`

GetSupportSshTelnetTunnelOk returns a tuple with the SupportSshTelnetTunnel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportSshTelnetTunnel

`func (o *NatTraversalTunnelGridVONatTraversalTunnelVO) SetSupportSshTelnetTunnel(v bool)`

SetSupportSshTelnetTunnel sets SupportSshTelnetTunnel field to given value.

### HasSupportSshTelnetTunnel

`func (o *NatTraversalTunnelGridVONatTraversalTunnelVO) HasSupportSshTelnetTunnel() bool`

HasSupportSshTelnetTunnel returns a boolean if a field has been set.

### GetTotalRows

`func (o *NatTraversalTunnelGridVONatTraversalTunnelVO) GetTotalRows() int64`

GetTotalRows returns the TotalRows field if non-nil, zero value otherwise.

### GetTotalRowsOk

`func (o *NatTraversalTunnelGridVONatTraversalTunnelVO) GetTotalRowsOk() (*int64, bool)`

GetTotalRowsOk returns a tuple with the TotalRows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalRows

`func (o *NatTraversalTunnelGridVONatTraversalTunnelVO) SetTotalRows(v int64)`

SetTotalRows sets TotalRows field to given value.

### HasTotalRows

`func (o *NatTraversalTunnelGridVONatTraversalTunnelVO) HasTotalRows() bool`

HasTotalRows returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


