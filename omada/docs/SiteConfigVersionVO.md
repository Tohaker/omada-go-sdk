# SiteConfigVersionVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AclVersion** | Pointer to **int32** | Gateway ACL Version of current Site. 1:Gateway does not support two directions acl. 2: Gateway support two directions acl. | [optional] 
**DdnsVersion** | Pointer to **int32** | Gateway DDNS Version of current Site. 1:Gateway does not support Dynamic DNS V2. 2: Gateway support Dynamic DNS V2. | [optional] 
**DpiVersion** | Pointer to **int32** | Gateway DPI Version of current Site. 1:Gateway does not support DPI standard V2. 2: Gateway supports DPI standard V2. | [optional] 
**QosVersion** | Pointer to **int32** | Gateway QoS Version of current Site. 1: Gateway support QoS V1. 2: Gateway supports QoS V2. | [optional] 
**UrlFilterVersion** | Pointer to **int32** | Gateway url_filter Version of current Site. 1: Gateway support url_filter V1. 2: Gateway supports url_filter V2. | [optional] 
**VlanVersion** | Pointer to **int32** | Gateway VLAN Version of current Site. 1:Gateway does not support Tagged Mode. 2: Gateway VLAN is Tagged Mode. | [optional] 

## Methods

### NewSiteConfigVersionVO

`func NewSiteConfigVersionVO() *SiteConfigVersionVO`

NewSiteConfigVersionVO instantiates a new SiteConfigVersionVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSiteConfigVersionVOWithDefaults

`func NewSiteConfigVersionVOWithDefaults() *SiteConfigVersionVO`

NewSiteConfigVersionVOWithDefaults instantiates a new SiteConfigVersionVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAclVersion

`func (o *SiteConfigVersionVO) GetAclVersion() int32`

GetAclVersion returns the AclVersion field if non-nil, zero value otherwise.

### GetAclVersionOk

`func (o *SiteConfigVersionVO) GetAclVersionOk() (*int32, bool)`

GetAclVersionOk returns a tuple with the AclVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAclVersion

`func (o *SiteConfigVersionVO) SetAclVersion(v int32)`

SetAclVersion sets AclVersion field to given value.

### HasAclVersion

`func (o *SiteConfigVersionVO) HasAclVersion() bool`

HasAclVersion returns a boolean if a field has been set.

### GetDdnsVersion

`func (o *SiteConfigVersionVO) GetDdnsVersion() int32`

GetDdnsVersion returns the DdnsVersion field if non-nil, zero value otherwise.

### GetDdnsVersionOk

`func (o *SiteConfigVersionVO) GetDdnsVersionOk() (*int32, bool)`

GetDdnsVersionOk returns a tuple with the DdnsVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDdnsVersion

`func (o *SiteConfigVersionVO) SetDdnsVersion(v int32)`

SetDdnsVersion sets DdnsVersion field to given value.

### HasDdnsVersion

`func (o *SiteConfigVersionVO) HasDdnsVersion() bool`

HasDdnsVersion returns a boolean if a field has been set.

### GetDpiVersion

`func (o *SiteConfigVersionVO) GetDpiVersion() int32`

GetDpiVersion returns the DpiVersion field if non-nil, zero value otherwise.

### GetDpiVersionOk

`func (o *SiteConfigVersionVO) GetDpiVersionOk() (*int32, bool)`

GetDpiVersionOk returns a tuple with the DpiVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDpiVersion

`func (o *SiteConfigVersionVO) SetDpiVersion(v int32)`

SetDpiVersion sets DpiVersion field to given value.

### HasDpiVersion

`func (o *SiteConfigVersionVO) HasDpiVersion() bool`

HasDpiVersion returns a boolean if a field has been set.

### GetQosVersion

`func (o *SiteConfigVersionVO) GetQosVersion() int32`

GetQosVersion returns the QosVersion field if non-nil, zero value otherwise.

### GetQosVersionOk

`func (o *SiteConfigVersionVO) GetQosVersionOk() (*int32, bool)`

GetQosVersionOk returns a tuple with the QosVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQosVersion

`func (o *SiteConfigVersionVO) SetQosVersion(v int32)`

SetQosVersion sets QosVersion field to given value.

### HasQosVersion

`func (o *SiteConfigVersionVO) HasQosVersion() bool`

HasQosVersion returns a boolean if a field has been set.

### GetUrlFilterVersion

`func (o *SiteConfigVersionVO) GetUrlFilterVersion() int32`

GetUrlFilterVersion returns the UrlFilterVersion field if non-nil, zero value otherwise.

### GetUrlFilterVersionOk

`func (o *SiteConfigVersionVO) GetUrlFilterVersionOk() (*int32, bool)`

GetUrlFilterVersionOk returns a tuple with the UrlFilterVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrlFilterVersion

`func (o *SiteConfigVersionVO) SetUrlFilterVersion(v int32)`

SetUrlFilterVersion sets UrlFilterVersion field to given value.

### HasUrlFilterVersion

`func (o *SiteConfigVersionVO) HasUrlFilterVersion() bool`

HasUrlFilterVersion returns a boolean if a field has been set.

### GetVlanVersion

`func (o *SiteConfigVersionVO) GetVlanVersion() int32`

GetVlanVersion returns the VlanVersion field if non-nil, zero value otherwise.

### GetVlanVersionOk

`func (o *SiteConfigVersionVO) GetVlanVersionOk() (*int32, bool)`

GetVlanVersionOk returns a tuple with the VlanVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVlanVersion

`func (o *SiteConfigVersionVO) SetVlanVersion(v int32)`

SetVlanVersion sets VlanVersion field to given value.

### HasVlanVersion

`func (o *SiteConfigVersionVO) HasVlanVersion() bool`

HasVlanVersion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


