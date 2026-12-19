# OswAclSelectableNetworksOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]LanNetworkVO**](LanNetworkVO.md) | The list of items. | [optional] 
**SupportDefault** | Pointer to **bool** | Whether the Default VLAN can be selected. | [optional] 

## Methods

### NewOswAclSelectableNetworksOpenApiVO

`func NewOswAclSelectableNetworksOpenApiVO() *OswAclSelectableNetworksOpenApiVO`

NewOswAclSelectableNetworksOpenApiVO instantiates a new OswAclSelectableNetworksOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOswAclSelectableNetworksOpenApiVOWithDefaults

`func NewOswAclSelectableNetworksOpenApiVOWithDefaults() *OswAclSelectableNetworksOpenApiVO`

NewOswAclSelectableNetworksOpenApiVOWithDefaults instantiates a new OswAclSelectableNetworksOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *OswAclSelectableNetworksOpenApiVO) GetData() []LanNetworkVO`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *OswAclSelectableNetworksOpenApiVO) GetDataOk() (*[]LanNetworkVO, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *OswAclSelectableNetworksOpenApiVO) SetData(v []LanNetworkVO)`

SetData sets Data field to given value.

### HasData

`func (o *OswAclSelectableNetworksOpenApiVO) HasData() bool`

HasData returns a boolean if a field has been set.

### GetSupportDefault

`func (o *OswAclSelectableNetworksOpenApiVO) GetSupportDefault() bool`

GetSupportDefault returns the SupportDefault field if non-nil, zero value otherwise.

### GetSupportDefaultOk

`func (o *OswAclSelectableNetworksOpenApiVO) GetSupportDefaultOk() (*bool, bool)`

GetSupportDefaultOk returns a tuple with the SupportDefault field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportDefault

`func (o *OswAclSelectableNetworksOpenApiVO) SetSupportDefault(v bool)`

SetSupportDefault sets SupportDefault field to given value.

### HasSupportDefault

`func (o *OswAclSelectableNetworksOpenApiVO) HasSupportDefault() bool`

HasSupportDefault returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


